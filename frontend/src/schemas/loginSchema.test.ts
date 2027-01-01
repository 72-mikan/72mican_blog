import { describe, expect, it } from "vitest";
import { loginSchema } from "./loginSchema";

const valid = {
  email: " Admin@Example.com ",
  password: "password",
  totp_code: "123456",
  turnstile_token: "token",
};

describe("loginSchema", () => {
  it("正しい入力を受け付ける（前後の空白は除く）", () => {
    const r = loginSchema.safeParse(valid);
    expect(r.success).toBe(true);
    expect(r.data?.email).toBe("Admin@Example.com");
  });

  it.each([
    ["email", ""],
    ["email", "not-an-email"],
    ["email", `${"a".repeat(250)}@x.jp`],
    ["password", ""],
    ["password", "a".repeat(129)],
    ["totp_code", "12345"],
    ["totp_code", "12345a"],
    ["totp_code", "1234567"],
    ["turnstile_token", ""],
  ])("%s = %j はエラー", (field, value) => {
    const r = loginSchema.safeParse({ ...valid, [field]: value });
    expect(r.success).toBe(false);
    expect(r.error?.issues[0].path[0]).toBe(field);
  });
});
