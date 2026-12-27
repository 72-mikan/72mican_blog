import "server-only";

import { redirect } from "next/navigation";
import { fetchMe } from "@/apis/auth.server";
import { getSessionToken } from "@/lib/session";
import type { AdminMe } from "@/types/auth";

export type AdminSession = { token: string; me: AdminMe };

// requireAdmin はログイン中の管理者を返す。ログインしていない（Cookie がない・Go がセッションを認めない）ならログイン画面へ。
// 本当の認可は Go が行う（ここでの確認は画面遷移のため）。管理画面の Server Component・Server Action で使う
export async function requireAdmin(): Promise<AdminSession> {
  const token = await getSessionToken();
  if (!token) redirect("/admin/login");
  const res = await fetchMe(token);
  if (!res.isSuccess) {
    if (res.error.code === "UNAUTHENTICATED") redirect("/admin/login");
    throw new Error(`管理者の確認に失敗しました: ${res.error.code}`);
  }
  return { token, me: res.data };
}
