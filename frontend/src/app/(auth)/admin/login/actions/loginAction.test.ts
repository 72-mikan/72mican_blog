import { beforeEach, describe, expect, it, vi } from "vitest";
import { err, ok } from "@/types/result";

const login = vi.fn();
vi.mock("@/apis/auth.server", () => ({
  login: (...a: unknown[]) => login(...a),
}));
const setSessionCookie = vi.fn();
vi.mock("@/lib/session", () => ({
  setSessionCookie: (...a: unknown[]) => setSessionCookie(...a),
}));
vi.mock("@/lib/clientIp", () => ({ getClientIp: async () => "203.0.113.1" }));
const redirect = vi.fn((url: string) => {
  throw new Error(`NEXT_REDIRECT ${url}`);
});
vi.mock("next/navigation", () => ({
  redirect: (url: string) => redirect(url),
}));

const { loginAction } = await import("./loginAction");

function form(values: Record<string, string>) {
  const fd = new FormData();
  for (const [k, v] of Object.entries(values)) fd.set(k, v);
  return fd;
}

const valid = {
  email: "admin@example.com",
  password: "pw",
  totp_code: "123456",
  turnstile_token: "t",
};

describe("loginAction", () => {
  beforeEach(() => {
    login.mockReset();
    setSessionCookie.mockReset();
  });

  it("入力が正しくなければ Go を呼ばない", async () => {
    const state = await loginAction(
      { status: "idle" },
      form({ ...valid, totp_code: "12" }),
    );
    expect(state.status).toBe("error");
    expect(state.fieldErrors?.totp_code).toBeDefined();
    expect(login).not.toHaveBeenCalled();
  });

  it("成功したら Cookie にトークンを保存して管理画面へ", async () => {
    login.mockResolvedValue(
      ok({
        session_token: "tok",
        expires_at: "2027-01-01T00:00:00Z",
        user: { id: "1", display_name: "m" },
      }),
    );
    await expect(loginAction({ status: "idle" }, form(valid))).rejects.toThrow(
      "NEXT_REDIRECT /admin",
    );
    expect(login).toHaveBeenCalledWith(valid, "203.0.113.1");
    expect(setSessionCookie).toHaveBeenCalledWith(
      "tok",
      new Date("2027-01-01T00:00:00Z"),
    );
  });

  it("認証の失敗は、どの項目が違ったかを教えないメッセージ。パスワードは戻さない", async () => {
    login.mockResolvedValue(
      err("INVALID_CREDENTIALS", "x", { statusCode: 401 }),
    );
    const state = await loginAction({ status: "idle" }, form(valid));
    expect(state).toEqual({
      status: "error",
      message: "メールアドレス、パスワード、または認証コードが正しくありません",
      email: "admin@example.com",
    });
    expect(setSessionCookie).not.toHaveBeenCalled();
  });

  it("試行回数の上限", async () => {
    login.mockResolvedValue(err("TOO_MANY_REQUESTS", "x"));
    const state = await loginAction({ status: "idle" }, form(valid));
    expect(state.message).toContain("しばらくログインできません");
  });
});
