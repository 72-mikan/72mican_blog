import "server-only";

import { request } from "@/lib/request";
import type { AdminMe, LoginResponse } from "@/types/auth";
import { ok, type Result } from "@/types/result";

export type LoginInput = {
  email: string;
  password: string;
  totp_code: string;
  turnstile_token: string;
};

// API-A01 ログイン
export async function login(
  input: LoginInput,
  clientIp?: string,
): Promise<Result<LoginResponse>> {
  const res = await request<{ data: LoginResponse }>(
    "/api/v1/admin/auth/login",
    {
      method: "POST",
      body: input,
      clientIp,
      cache: "no-store",
    },
  );
  return res.isSuccess ? ok(res.data.data) : res;
}

// API-A02 ログアウト（Go のセッションを消す）
export async function logout(sessionToken: string): Promise<Result<void>> {
  return request<void>("/api/v1/admin/auth/logout", {
    method: "POST",
    sessionToken,
  });
}

// API-A03 ログイン中の管理者
export async function fetchMe(sessionToken: string): Promise<Result<AdminMe>> {
  const res = await request<{ data: AdminMe }>("/api/v1/admin/auth/me", {
    sessionToken,
  });
  return res.isSuccess ? ok(res.data.data) : res;
}
