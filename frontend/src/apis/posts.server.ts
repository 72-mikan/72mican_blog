import "server-only";

import { CACHE_TAGS, LIST_REVALIDATE_SECONDS } from "@/constants/cacheTags";
import { request } from "@/lib/request";
import type { FeedItem, PublicPost, PublicPostList } from "@/types/post";
import { err, ok, type Result } from "@/types/result";
import { isValidSlug } from "@/utils/slug";

// 公開記事は管理者の更新時にだけ変わるので Data Cache を使い、更新時にタグで再検証する（設計/08 §3）。

export async function fetchPublicPosts(
  page: number,
  tagSlug?: string,
): Promise<Result<PublicPostList>> {
  const query = new URLSearchParams({ page: String(page) });
  if (tagSlug) query.set("tag", tagSlug);
  return request<PublicPostList>(`/api/v1/posts?${query.toString()}`, {
    cache: "force-cache",
    next: { tags: [CACHE_TAGS.posts], revalidate: LIST_REVALIDATE_SECONDS },
  });
}

export async function fetchPublicPost(
  slug: string,
): Promise<Result<PublicPost>> {
  // 404 のときもタグを付けておく。公開前にアクセスされて 404 がキャッシュされても、公開時の再検証で消せるようにするため
  const res = await request<{ data: PublicPost }>(
    `/api/v1/posts/${encodeURIComponent(slug)}`,
    {
      cache: "force-cache",
      next: { tags: [CACHE_TAGS.post(slug), CACHE_TAGS.postDetails] },
    },
  );
  return res.isSuccess ? ok(res.data.data) : res;
}

// 公開中の記事の slug 一覧。一覧にない slug は Go を呼ばずに 404 にする（DB を不要に起こさないため。設計/08 §3.4）
export async function fetchPublicSlugs(): Promise<Result<string[]>> {
  const res = await request<{ data: FeedItem[] }>("/api/v1/feed", {
    cache: "force-cache",
    next: { tags: [CACHE_TAGS.posts], revalidate: LIST_REVALIDATE_SECONDS },
  });
  return res.isSuccess ? ok(res.data.data.map((p) => p.slug)) : res;
}

// loadPublicPost は記事詳細を取得する。形式の違う slug や、公開中の slug 一覧（キャッシュ済み）にない slug は
// Go を呼ばずに NOT_FOUND を返す（存在しない URL へのアクセスで DB を起こさないため。設計/08 §3.4）。
// 記事詳細の画面と generateMetadata の両方でこれを使う。
export async function loadPublicPost(
  slug: string,
): Promise<Result<PublicPost>> {
  if (!isValidSlug(slug)) return err("NOT_FOUND", "見つかりませんでした");
  const slugs = await fetchPublicSlugs();
  if (slugs.isSuccess && !slugs.data.includes(slug)) {
    return err("NOT_FOUND", "見つかりませんでした");
  }
  return fetchPublicPost(slug);
}
