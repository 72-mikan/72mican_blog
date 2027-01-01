import { describe, expect, it } from "vitest";
import { statusOptions, submitLabel } from "./statusOptions";

describe("statusOptions", () => {
  it("新規作成では非公開を選べない", () => {
    expect(statusOptions(null)).toEqual(["draft", "published", "scheduled"]);
  });
  it("状態遷移図にない遷移は選べない（下書き → 非公開、公開 → 予約）", () => {
    expect(statusOptions("draft")).not.toContain("private");
    expect(statusOptions("published")).not.toContain("scheduled");
    expect(statusOptions("private")).toEqual([
      "private",
      "published",
      "scheduled",
      "draft",
    ]);
  });
  it("保存ボタンの文言", () => {
    expect(submitLabel("draft", null)).toBe("下書き保存");
    expect(submitLabel("published", null)).toBe("公開する");
    expect(submitLabel("scheduled", "draft")).toBe("予約する");
    expect(submitLabel("private", "published")).toBe("非公開で保存");
    expect(submitLabel("published", "published")).toBe("更新する");
  });
});
