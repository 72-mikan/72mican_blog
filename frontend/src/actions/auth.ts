"use server";

import { redirect } from "next/navigation";
import { logout } from "@/apis/auth.server";
import { clearSessionCookie, getSessionToken } from "@/lib/session";

// ログアウト。Go のセッションを消してから Cookie を消す（Go で消せなくても Cookie は消す）
export async function logoutAction(): Promise<void> {
  const token = await getSessionToken();
  if (token) {
    const res = await logout(token);
    if (!res.isSuccess && res.error.code !== "UNAUTHENTICATED") {
      console.error("logout failed", { code: res.error.code });
    }
  }
  await clearSessionCookie();
  redirect("/admin/login");
}
