"use server";

import { updateTag } from "next/cache";
import {
  createTag,
  deleteTag,
  updateTag as updateTagApi,
} from "@/apis/adminTags.server";
import { CACHE_TAGS } from "@/constants/cacheTags";
import { tagSchema, type TagValues } from "@/schemas/tagSchema";
import type { AdminTag } from "@/types/adminPost";
import { err, type Result } from "@/types/result";
import { adminErrorMessage } from "./messages";
import { withSession } from "./session";

// タグの作成・更新・削除。タグ名は一覧・記事詳細にも出るので tags・posts・post-details を再検証する（設計/08 §3.3）
function revalidateTagCaches() {
  updateTag(CACHE_TAGS.tags);
  updateTag(CACHE_TAGS.posts);
  updateTag(CACHE_TAGS.postDetails);
}

function finish<T>(res: Result<T>): Result<T> {
  if (res.isSuccess) {
    revalidateTagCaches();
    return res;
  }
  return {
    ...res,
    error: { ...res.error, message: adminErrorMessage(res.error, "タグ") },
  };
}

function invalid(values: TagValues): Result<never> | null {
  const parsed = tagSchema.safeParse(values);
  if (parsed.success) return null;
  return err("VALIDATION_ERROR", "入力内容を確認してください", {
    details: parsed.error.issues.map((i) => ({
      field: String(i.path[0]),
      message: i.message,
    })),
  });
}

export async function createTagAction(
  values: TagValues,
): Promise<Result<AdminTag>> {
  const bad = invalid(values);
  if (bad) return bad;
  const v = tagSchema.parse(values);
  return finish(await withSession((token) => createTag(token, v)));
}

export async function updateTagAction(
  id: string,
  values: TagValues,
): Promise<Result<AdminTag>> {
  const bad = invalid(values);
  if (bad) return bad;
  const v = tagSchema.parse(values);
  return finish(await withSession((token) => updateTagApi(token, id, v)));
}

export async function deleteTagAction(id: string): Promise<Result<void>> {
  return finish(await withSession((token) => deleteTag(token, id)));
}
