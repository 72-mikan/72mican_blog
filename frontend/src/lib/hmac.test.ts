import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { hmacHex, signatureMessage, unixTimestamp } from "./hmac";

type Vector = {
  name: string;
  timestamp: string;
  method: string;
  path: string;
  body: string;
  message: string;
  signature: string;
};

// Go のテスト（internal/hmacsig）と同じファイルを読む。compose の web では /backend/testdata にマウントしている
const vectors = JSON.parse(
  readFileSync(
    // テストは frontend/ で実行する（jsdom では import.meta.url が file: にならないため cwd から辿る）
    resolve(process.cwd(), "../backend/testdata/hmac_vectors.json"),
    "utf8",
  ),
) as { secret: string; vectors: Vector[] };

describe("HMAC 署名（Go と同じテストベクタ）", () => {
  it("テストベクタがある", () => {
    expect(vectors.vectors.length).toBeGreaterThan(0);
  });

  it.each(vectors.vectors)("$name", async (v) => {
    const message = await signatureMessage(
      v.timestamp,
      v.method,
      v.path,
      v.body,
    );
    expect(message).toBe(v.message);
    expect(await hmacHex(vectors.secret, message)).toBe(v.signature);
  });
});

describe("unixTimestamp", () => {
  it("秒単位の文字列", () => {
    expect(unixTimestamp(new Date(1798380000123))).toBe("1798380000");
  });
});
