import "server-only";

import { fetchAdminPost } from "@/apis/adminPosts.server";
import { fetchAdminTags } from "@/apis/adminTags.server";
import { requireAdmin } from "@/lib/auth";
import type { AdminPost, AdminTag } from "@/types/adminPost";
import { ok, type Result } from "@/types/result";

export async function loadTags(): Promise<Result<AdminTag[]>> {
  const { token } = await requireAdmin();
  const res = await fetchAdminTags(token);
  return res.isSuccess
    ? ok(res.data.map(({ id, name, slug }) => ({ id, name, slug })))
    : res;
}

export async function loadPost(id: string): Promise<Result<AdminPost>> {
  const { token } = await requireAdmin();
  return fetchAdminPost(token, id);
}

export function publishTime(): string {
  return process.env.NEXT_PUBLIC_SCHEDULED_PUBLISH_TIME || "07:00";
}
