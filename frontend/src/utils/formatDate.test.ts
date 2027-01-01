import { describe, expect, it } from "vitest";
import { formatDate, formatDateTime, isoDate } from "./formatDate";

describe("formatDate", () => {
  it("JST の日付で表示する（UTC では前日でも）", () => {
    expect(formatDate("2026-12-24T22:00:00Z")).toBe("2026/12/25");
    expect(isoDate("2026-12-24T22:00:00Z")).toBe("2026-12-25");
  });
  it("日時も JST", () => {
    expect(formatDateTime("2026-12-31T22:00:00Z")).toBe("2027/01/01 07:00");
  });
});
