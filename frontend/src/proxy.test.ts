import { NextRequest } from "next/server";
import { describe, expect, it } from "vitest";
import { proxy } from "./proxy";

function req(path: string, cookie?: string) {
  return new NextRequest(new URL(path, "http://localhost:3000"), {
    headers: cookie ? { cookie } : {},
  });
}

describe("proxy", () => {
  it.each(["/admin", "/admin/posts/new", "/admin/tags?x=1"])(
    "未ログインで %s を開くとログイン画面に移る",
    (path) => {
      const res = proxy(req(path));
      expect(res.status).toBe(307);
      expect(res.headers.get("location")).toBe(
        "http://localhost:3000/admin/login",
      );
    },
  );

  it("ログイン画面はそのまま表示する（nonce なしの CSP、noindex）", () => {
    const res = proxy(req("/admin/login"));
    expect(res.headers.get("location")).toBeNull();
    expect(res.headers.get("x-middleware-next")).toBe("1");
    const csp = res.headers.get("content-security-policy") ?? "";
    expect(csp).toContain("https://challenges.cloudflare.com");
    expect(csp).not.toContain("nonce-");
    expect(res.headers.get("x-robots-tag")).toBe("noindex, nofollow");
  });

  it("Cookie があれば通し、nonce つきの CSP を付ける", () => {
    const res = proxy(req("/admin", "__Host-session=abc"));
    expect(res.headers.get("location")).toBeNull();
    const csp = res.headers.get("content-security-policy") ?? "";
    expect(csp).toMatch(
      /script-src 'self' 'nonce-[A-Za-z0-9+/=]+' 'strict-dynamic'/,
    );
    expect(csp).toContain("frame-ancestors 'none'");
    expect(res.headers.get("x-robots-tag")).toBe("noindex, nofollow");
    expect(res.headers.get("cache-control")).toBe("private, no-store");
  });

  it("nonce は毎回変わる", () => {
    const a = proxy(req("/admin", "__Host-session=abc")).headers.get(
      "content-security-policy",
    );
    const b = proxy(req("/admin", "__Host-session=abc")).headers.get(
      "content-security-policy",
    );
    expect(a).not.toBe(b);
  });

  it("空の Cookie は未ログインとして扱う", () => {
    expect(proxy(req("/admin", "__Host-session=")).status).toBe(307);
  });
});
