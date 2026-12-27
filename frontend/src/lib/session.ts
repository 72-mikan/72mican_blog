import "server-only";

import { cookies } from "next/headers";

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
  (await cookies()).set(SESSION_COOKIE, token, {
    httpOnly: true,
    secure: true,
    sameSite: "lax",
    path: "/",
    expires: expiresAt,
  });
}

export async function clearSessionCookie(): Promise<void> {
  (await cookies()).set(SESSION_COOKIE, "", {
    httpOnly: true,
    secure: true,
    sameSite: "lax",
    path: "/",
    maxAge: 0,
  });
}
