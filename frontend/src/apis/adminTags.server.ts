import "server-only";

import { request } from "@/lib/request";
import type { AdminTag, AdminTagWithCount } from "@/types/adminPost";
import { ok, type Result } from "@/types/result";

export async function fetchAdminTags(
  token: string,
): Promise<Result<AdminTagWithCount[]>> {
  const res = await request<{ data: AdminTagWithCount[] }>(
    "/api/v1/admin/tags",
    { sessionToken: token },
  );
  return res.isSuccess ? ok(res.data.data) : res;
}

export async function createTag(
  token: string,
  body: { name: string; slug: string },
): Promise<Result<AdminTag>> {
  const res = await request<{ data: AdminTag }>("/api/v1/admin/tags", {
    method: "POST",
    body,
    sessionToken: token,
  });
  return res.isSuccess ? ok(res.data.data) : res;
}

export async function updateTag(
  token: string,
  id: string,
  body: { name: string; slug: string },
): Promise<Result<AdminTag>> {
  const res = await request<{ data: AdminTag }>(
    `/api/v1/admin/tags/${encodeURIComponent(id)}`,
    {
      method: "PUT",
      body,
      sessionToken: token,
    },
  );
  return res.isSuccess ? ok(res.data.data) : res;
}

export async function deleteTag(
  token: string,
  id: string,
): Promise<Result<void>> {
  return request<void>(`/api/v1/admin/tags/${encodeURIComponent(id)}`, {
    method: "DELETE",
    sessionToken: token,
  });
}
