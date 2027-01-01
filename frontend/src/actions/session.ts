import "server-only";

import { redirect } from "next/navigation";
import { getSessionToken } from "@/lib/session";
import type { Result } from "@/types/result";

// withSession は Cookie のトークンを Go に渡して処理する。
// Server Action は誰でも呼べるので、必ず Go にトークンを渡して確認させる（非公開「セキュリティ設計」§5.2）。
// トークンがない・Go が認めない（期限切れなど）ならログイン画面へ。
export async function withSession<T>(
  fn: (token: string) => Promise<Result<T>>,
): Promise<Result<T>> {
  const token = await getSessionToken();
  if (!token) redirect("/admin/login");
  const res = await fn(token);
  if (!res.isSuccess && res.error.code === "UNAUTHENTICATED")
    redirect("/admin/login");
  return res;
}
