import { describe, expect, it } from "vitest";
import { parseTagPath } from "./parseTagPath";

describe("parseTagPath", () => {
  it("/tags はタグ一覧", () => {
    expect(parseTagPath(undefined)).toEqual({ kind: "index" });
    expect(parseTagPath([])).toEqual({ kind: "index" });
  });
  it("/tags/{slug} と /tags/{slug}/page/{n}", () => {
    expect(parseTagPath(["go"])).toEqual({
      kind: "tag",
      tagSlug: "go",
      page: 1,
    });
    expect(parseTagPath(["go", "page", "3"])).toEqual({
      kind: "tag",
      tagSlug: "go",
      page: 3,
    });
  });
  it.each([
    [["Go"]],
    [["go", "x"]],
    [["go", "page"]],
    [["go", "page", "1"]],
    [["go", "page", "x"]],
    [["go", "page", "2", "x"]],
  ])("%j は null（404）", (segments) => {
    expect(parseTagPath(segments)).toBeNull();
  });
});
