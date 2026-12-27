import "server-only";

import { CACHE_TAGS, LIST_REVALIDATE_SECONDS } from "@/constants/cacheTags";
import { request } from "@/lib/request";
import { ok, type Result } from "@/types/result";
import type { PublicTag } from "@/types/tag";

// タグ一覧（公開中の記事があるタグだけ、記事数つき）。記事の公開・非公開でも記事数が変わるので posts タグも付ける
export async function fetchPublicTags(): Promise<Result<PublicTag[]>> {
  const res = await request<{ data: PublicTag[] }>("/api/v1/tags", {
    cache: "force-cache",
    next: {
      tags: [CACHE_TAGS.tags, CACHE_TAGS.posts],
      revalidate: LIST_REVALIDATE_SECONDS,
    },
  });
  return res.isSuccess ? ok(res.data.data) : res;
}
