import { describe, expect, it } from "vitest";
import { adminCsp, loginCsp, newNonce, originOf, publicCsp } from "./csp";

describe("CSP", () => {
  it("公開画面: 画像の配信元を許可し、埋め込みを禁止する。本番では eval を許可しない", () => {
    const csp = publicCsp({
      isDev: false,
      mediaOrigin: "https://media.example.com",
    });
    expect(csp).toContain("img-src 'self' https://media.example.com data:");
    expect(csp).toContain("frame-ancestors 'none'");
    expect(csp).toContain("object-src 'none'");
    expect(csp).not.toContain("unsafe-eval");
    expect(publicCsp({ isDev: true })).toContain("'unsafe-eval'");
  });

  it("ログイン画面: Turnstile を読み込める", () => {
    const csp = loginCsp({ isDev: false });
    expect(csp).toContain("frame-src https://challenges.cloudflare.com");
    expect(csp).toMatch(
      /script-src [^;]*https:\/\/challenges\.cloudflare\.com/,
    );
  });

  it("管理画面: nonce つき", () => {
    const csp = adminCsp("abc", {
      isDev: false,
      r2Origin: "https://x.r2.cloudflarestorage.com",
    });
    expect(csp).toContain("'nonce-abc'");
    expect(csp).toContain(
      "connect-src 'self' https://x.r2.cloudflarestorage.com",
    );
    expect(csp).not.toContain("unsafe-eval");
  });

  it("nonce は 16 バイトの乱数", () => {
    expect(atob(newNonce())).toHaveLength(16);
    expect(newNonce()).not.toBe(newNonce());
  });

  it("originOf", () => {
    expect(originOf("https://media.example.com/a/b")).toBe(
      "https://media.example.com",
    );
    expect(originOf("not a url")).toBeUndefined();
    expect(originOf(undefined)).toBeUndefined();
  });
});
