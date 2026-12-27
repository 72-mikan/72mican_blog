import { describe, expect, it } from "vitest";
import { slugify } from "./slugify";

describe("slugify", () => {
  it.each([
    ["Hello World", "hello-world"],
    ["Next.js 16 の新機能", "next-js-16"],
    ["  --Go!!  ", "go"],
    ["日本語だけ", ""],
    ["ＡＢＣ　１２３", "abc-123"],
  ])("%s → %s", (title, want) => {
    expect(slugify(title)).toBe(want);
  });
});
