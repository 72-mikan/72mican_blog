import { NextResponse, type NextRequest } from "next/server";
import { adminCsp, loginCsp, newNonce, originOf } from "@/lib/csp";

// /admin/* の入口（設計/08 §7）。
// 1. Cookie がなければログイン画面へ移す（画面遷移のためだけの確認。本当の認可は Go が行う）
// 2. 管理画面に CSP（ログイン後は nonce つき）と X-Robots-Tag: noindex を付ける
const SESSION_COOKIE = "__Host-session";
const LOGIN_PATH = "/admin/login";

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const isDev = process.env.NODE_ENV === "development";
  const mediaOrigin = originOf(process.env.NEXT_PUBLIC_MEDIA_BASE_URL);

  if (pathname === LOGIN_PATH) {
    const res = NextResponse.next();
    res.headers.set(
      "Content-Security-Policy",
      loginCsp({ isDev, mediaOrigin }),
    );
    res.headers.set("X-Robots-Tag", "noindex, nofollow");
    return res;
  }

  if (!request.cookies.get(SESSION_COOKIE)?.value) {
    const url = request.nextUrl.clone();
    url.pathname = LOGIN_PATH;
    url.search = "";
    const res = NextResponse.redirect(url);
    res.headers.set("X-Robots-Tag", "noindex, nofollow");
    return res;
  }

  const nonce = newNonce();
  const csp = adminCsp(nonce, { isDev, mediaOrigin });
  // Next.js はリクエストの CSP ヘッダーから nonce を読み、自分の script に付ける
  const requestHeaders = new Headers(request.headers);
  requestHeaders.set("x-nonce", nonce);
  requestHeaders.set("Content-Security-Policy", csp);
  const res = NextResponse.next({ request: { headers: requestHeaders } });
  res.headers.set("Content-Security-Policy", csp);
  res.headers.set("X-Robots-Tag", "noindex, nofollow");
  res.headers.set("Cache-Control", "private, no-store");
  return res;
}

export const config = {
  matcher: ["/admin", "/admin/:path*"],
};
