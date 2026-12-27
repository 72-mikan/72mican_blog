import "server-only";

import { request } from "@/lib/request";
import type {
  AdminPost,
  AdminPostList,
  DeletePostResult,
  PostPayload,
  PostStatus,
  StatusChangeResult,
  UpdatePostResult,
} from "@/types/adminPost";
import { ok, type Result } from "@/types/result";

// 管理 API（設計/06 §2.4）。セッション付きなので request が必ず no-store にする（キャッシュしない）

function unwrap<T>(res: Result<{ data: T }>): Result<T> {
  return res.isSuccess ? ok(res.data.data) : res;
}

export async function fetchAdminPosts(
  token: string,
  query: { status?: PostStatus; page: number },
): Promise<Result<AdminPostList>> {
  const q = new URLSearchParams({ page: String(query.page) });
  if (query.status) q.set("status", query.status);
  return request<AdminPostList>(`/api/v1/admin/posts?${q.toString()}`, {
    sessionToken: token,
  });
}

export async function fetchAdminPost(
  token: string,
  id: string,
): Promise<Result<AdminPost>> {
  return unwrap(
    await request<{ data: AdminPost }>(
      `/api/v1/admin/posts/${encodeURIComponent(id)}`,
      { sessionToken: token },
    ),
  );
}

export async function createPost(
  token: string,
  payload: PostPayload,
): Promise<Result<AdminPost>> {
  return unwrap(
    await request<{ data: AdminPost }>("/api/v1/admin/posts", {
      method: "POST",
      body: payload,
      sessionToken: token,
    }),
  );
}

export async function updatePost(
  token: string,
  id: string,
  payload: PostPayload & { updated_at: string },
): Promise<Result<UpdatePostResult>> {
  return unwrap(
    await request<{ data: UpdatePostResult }>(
      `/api/v1/admin/posts/${encodeURIComponent(id)}`,
      {
        method: "PUT",
        body: payload,
        sessionToken: token,
      },
    ),
  );
}

export async function changePostStatus(
  token: string,
  id: string,
  body: {
    status: PostStatus;
    updated_at: string;
    published_at?: string | null;
    scheduled_date?: string | null;
  },
): Promise<Result<StatusChangeResult>> {
  return unwrap(
    await request<{ data: StatusChangeResult }>(
      `/api/v1/admin/posts/${encodeURIComponent(id)}/status`,
      {
        method: "PATCH",
        body,
        sessionToken: token,
      },
    ),
  );
}

export async function deletePost(
  token: string,
  id: string,
): Promise<Result<DeletePostResult>> {
  return unwrap(
    await request<{ data: DeletePostResult }>(
      `/api/v1/admin/posts/${encodeURIComponent(id)}`,
      {
        method: "DELETE",
        sessionToken: token,
      },
    ),
  );
}
