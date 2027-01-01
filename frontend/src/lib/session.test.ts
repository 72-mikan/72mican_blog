import { beforeEach, describe, expect, it, vi } from "vitest";
import { clearSessionCookie, setSessionCookie } from "./session";

const set = vi.hoisted(() => vi.fn());
vi.mock("next/headers", () => ({ cookies: async () => ({ set }) }));

describe("セッションの Cookie", () => {
  beforeEach(() => set.mockClear());

  it("トークンは HttpOnly で保存し、目印の Cookie にはトークンを入れない", async () => {
    const expires = new Date("2026-01-08T00:00:00Z");
    await setSessionCookie("secret-token", expires);
    expect(set).toHaveBeenCalledWith(
      "__Host-session",
      "secret-token",
      expect.objectContaining({ httpOnly: true, secure: true, expires }),
    );
    expect(set).toHaveBeenCalledWith(
      "admin_hint",
      "1",
      expect.objectContaining({ httpOnly: false, secure: true, expires }),
    );
  });

  it("ログアウトで両方の Cookie を消す", async () => {
    await clearSessionCookie();
    for (const name of ["__Host-session", "admin_hint"]) {
      expect(set).toHaveBeenCalledWith(
        name,
        "",
        expect.objectContaining({ maxAge: 0 }),
      );
    }
  });
});
