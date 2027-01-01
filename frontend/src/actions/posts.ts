"use server";

import { updateTag } from "next/cache";
import {
  changePostStatus,
  createPost,
  deletePost,
  updatePost,
} from "@/apis/adminPosts.server";
import {
  postFormSchema,
  type PostFormValues,
} from "@/app/(private)/admin/posts/schemas/postFormSchema";
import { CACHE_TAGS } from "@/constants/cacheTags";
import type { AdminPost, PostPayload, PostStatus } from "@/types/adminPost";
import { err, ok, type Result } from "@/types/result";
import { jstDateTimeLocalToIso } from "@/utils/jst";
import { adminErrorMessage } from "./messages";
import { withSession } from "./session";

// 記事の作成・更新・削除・ステータス変更。成功したら公開側のキャッシュをタグで再検証する（設計/08 §3.3）

function toPayload(v: PostFormValues): PostPayload {
  const scheduled = v.status === "scheduled";
  return {
    title: v.title,
    slug: v.slug,
    excerpt: v.excerpt,
    body_markdown: v.body_markdown,
    cover_media_id: null, // アイキャッチ画像の選択は Phase 2（画像管理）
    status: v.status,
    published_at: scheduled ? null : jstDateTimeLocalToIso(v.published_at),
    scheduled_date: scheduled ? v.scheduled_date : null,
    has_promotion: v.has_promotion,
    tag_ids: v.tag_ids,
  };
}

function invalidInput(
  issues: { path: PropertyKey[]; message: string }[],
): Result<never> {
  return err("VALIDATION_ERROR", "入力内容を確認してください", {
    details: issues.map((i) => ({
      field: String(i.path[0]),
      message: i.message,
    })),
  });
}

function withMessage<T>(res: Result<T>): Result<T> {
  return res.isSuccess
    ? res
    : {
        ...res,
        error: { ...res.error, message: adminErrorMessage(res.error) },
      };
}

export async function createPostAction(
  values: PostFormValues,
): Promise<Result<AdminPost>> {
  const parsed = postFormSchema.safeParse(values);
  if (!parsed.success) return invalidInput(parsed.error.issues);
  const res = await withSession((token) =>
    createPost(token, toPayload(parsed.data)),
  );
  if (res.isSuccess) {
    updateTag(CACHE_TAGS.posts);
    updateTag(CACHE_TAGS.tags);
  }
  return withMessage(res);
}

export async function updatePostAction(
  id: string,
  values: PostFormValues,
  updatedAt: string,
): Promise<Result<AdminPost>> {
  const parsed = postFormSchema.safeParse(values);
  if (!parsed.success) return invalidInput(parsed.error.issues);
  const res = await withSession((token) =>
    updatePost(token, id, { ...toPayload(parsed.data), updated_at: updatedAt }),
  );
  if (!res.isSuccess) return withMessage(res);
  updateTag(CACHE_TAGS.posts);
  updateTag(CACHE_TAGS.tags);
  updateTag(CACHE_TAGS.post(res.data.previous_slug));
  updateTag(CACHE_TAGS.post(res.data.post.slug));
  return ok(res.data.post);
}

export async function changePostStatusAction(
  id: string,
  status: PostStatus,
  updatedAt: string,
): Promise<Result<{ status: PostStatus }>> {
  const res = await withSession((token) =>
    changePostStatus(token, id, { status, updated_at: updatedAt }),
  );
  if (!res.isSuccess) return withMessage(res);
  // 変更の前か後に公開側に表示されていたときだけ再検証する（どちらも非表示なら公開側は変わらない）
  if (res.data.was_visible || res.data.is_visible) {
    updateTag(CACHE_TAGS.posts);
    updateTag(CACHE_TAGS.tags);
    updateTag(CACHE_TAGS.post(res.data.slug));
  }
  return ok({ status: res.data.status });
}

export async function deletePostAction(
  id: string,
): Promise<Result<{ id: string }>> {
  const res = await withSession((token) => deletePost(token, id));
  if (!res.isSuccess) return withMessage(res);
  updateTag(CACHE_TAGS.posts);
  updateTag(CACHE_TAGS.tags);
  updateTag(CACHE_TAGS.post(res.data.slug));
  return ok({ id: res.data.id });
}
