import { describe, expect, it } from "vitest";
import { parsePublicEnv, parseServerEnv } from "./env";

const secret = "a".repeat(64);

describe("parseServerEnv", () => {
  it("正しい値を受け付ける", () => {
    const env = parseServerEnv({
      API_BASE_URL: "http://api:8080",
      API_HMAC_SECRET: secret,
      CRON_SECRET: secret,
    });
    expect(env.API_BASE_URL).toBe("http://api:8080");
  });

  it("足りない値・形式の違う値はエラー。エラーに値そのものを出さない", () => {
    const bad = "not-a-secret-value";
    expect(() =>
      parseServerEnv({ API_BASE_URL: "http://api:8080", API_HMAC_SECRET: bad }),
    ).toThrowError(/API_HMAC_SECRET, CRON_SECRET/);
    try {
      parseServerEnv({
        API_BASE_URL: "x",
        API_HMAC_SECRET: bad,
        CRON_SECRET: secret,
      });
    } catch (e) {
      expect(String(e)).not.toContain(bad);
    }
  });

  it("大文字の 16 進数・短い値は受け付けない", () => {
    expect(() =>
      parseServerEnv({
        API_BASE_URL: "http://api:8080",
        API_HMAC_SECRET: "A".repeat(64),
        CRON_SECRET: "a".repeat(63),
      }),
    ).toThrowError();
  });
});

describe("parsePublicEnv", () => {
  const base = {
    NEXT_PUBLIC_SITE_URL: "http://localhost:3000",
    NEXT_PUBLIC_TURNSTILE_SITE_KEY: "1x00000000000000000000AA",
    NEXT_PUBLIC_MEDIA_BASE_URL: "http://localhost:9000",
  };

  it("公開時刻は省略すると 07:00", () => {
    expect(parsePublicEnv(base).NEXT_PUBLIC_SCHEDULED_PUBLISH_TIME).toBe(
      "07:00",
    );
  });

  it("公開時刻の形式を確かめる", () => {
    expect(() =>
      parsePublicEnv({ ...base, NEXT_PUBLIC_SCHEDULED_PUBLISH_TIME: "25:00" }),
    ).toThrowError();
  });
});
