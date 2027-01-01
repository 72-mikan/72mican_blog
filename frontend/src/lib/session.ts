import "server-only";

import { cookies } from "next/headers";
import { ADMIN_HINT_COOKIE, ADMIN_HINT_VALUE } from "@/constants/adminHint";

// ログインのセッショントークンを入れる Cookie（設計/08 §7）。
// __Host- 接頭辞で Secure・Path=/・Domain なしを強制する。HttpOnly でブラウザの JS からは読めない。
// （ブラウザは http://localhost でも Secure の Cookie を扱えるので、ローカルでも同じ設定にする）
export const SESSION_COOKIE = "__Host-session";

export async function getSessionToken(): Promise<string | undefined> {
  const value = (await cookies()).get(SESSION_COOKIE)?.value;
  return value || undefined;
}

export async function setSessionCookie(
  token: string,
  expiresAt: Date,
): Promise<void> {
  const store = await cookies();
  store.set(SESSION_COOKIE, token, {
    httpOnly: true,
    secure: true,
    sameSite: "lax",
    path: "/",
    expires: expiresAt,
  });
  // 公開画面に管理画面へのリンクを出すための目印（秘密の値は入れない）
  store.set(ADMIN_HINT_COOKIE, ADMIN_HINT_VALUE, {
    httpOnly: false,
    secure: true,
    sameSite: "lax",
    path: "/",
    expires: expiresAt,
  });
}

export async function clearSessionCookie(): Promise<void> {
  const store = await cookies();
  store.set(SESSION_COOKIE, "", {
    httpOnly: true,
    secure: true,
    sameSite: "lax",
    path: "/",
    maxAge: 0,
  });
  store.set(ADMIN_HINT_COOKIE, "", {
    httpOnly: false,
    secure: true,
    sameSite: "lax",
    path: "/",
    maxAge: 0,
  });
}
