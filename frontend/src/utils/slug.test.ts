import { describe, expect, it } from "vitest";
import { isValidSlug, parsePageNumber } from "./slug";

describe("isValidSlug", () => {
  it.each(["hello", "hello-world", "a1-b2-c3"])("%s は正しい", (s) => {
    expect(isValidSlug(s)).toBe(true);
  });
  it.each([
    "",
    "Hello",
    "a--b",
    "-a",
    "a-",
    "a_b",
    "日本語",
    "a".repeat(201),
    "../x",
  ])("%s は正しくない", (s) => {
    expect(isValidSlug(s)).toBe(false);
  });
});

describe("parsePageNumber", () => {
  it.each([
    ["1", 1],
    ["2", 2],
    ["99999", 99999],
  ])("%s → %i", (raw, want) => {
    expect(parsePageNumber(raw)).toBe(want);
  });
  it.each(["0", "01", "-1", "1.5", "x", "", "100000"])("%s は null", (raw) => {
    expect(parsePageNumber(raw)).toBeNull();
  });
});
