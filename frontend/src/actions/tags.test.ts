import { beforeEach, describe, expect, it, vi } from "vitest";
import { err, ok } from "@/types/result";

const updateTag = vi.fn();
vi.mock("next/cache", () => ({ updateTag: (t: string) => updateTag(t) }));
vi.mock("next/navigation", () => ({ redirect: vi.fn() }));
vi.mock("@/lib/session", () => ({ getSessionToken: async () => "tok" }));
const api = { createTag: vi.fn(), updateTag: vi.fn(), deleteTag: vi.fn() };
vi.mock("@/apis/adminTags.server", () => ({
  createTag: (...a: unknown[]) => api.createTag(...a),
  updateTag: (...a: unknown[]) => api.updateTag(...a),
  deleteTag: (...a: unknown[]) => api.deleteTag(...a),
}));

const { createTagAction, deleteTagAction, updateTagAction } =
  await import("./tags");
const tags = () => updateTag.mock.calls.map((c) => c[0]).sort();

describe("タグの Server Action", () => {
  beforeEach(() => {
    updateTag.mockReset();
    Object.values(api).forEach((f) => f.mockReset());
  });

  it.each([
    ["作成", () => createTagAction({ name: " Go ", slug: "go" }), "createTag"],
    [
      "更新",
      () => updateTagAction("1", { name: "Go", slug: "go" }),
      "updateTag",
    ],
    ["削除", () => deleteTagAction("1"), "deleteTag"],
  ] as const)(
    "%s: tags・posts・post-details を再検証する",
    async (_n, run, fn) => {
      api[fn].mockResolvedValue(ok({}));
      await run();
      expect(tags()).toEqual(["post-details", "posts", "tags"]);
    },
  );

  it("作成: 前後の空白を除いて送る", async () => {
    api.createTag.mockResolvedValue(ok({}));
    await createTagAction({ name: " Go ", slug: "go" });
    expect(api.createTag).toHaveBeenCalledWith("tok", {
      name: "Go",
      slug: "go",
    });
  });

  it("入力が正しくなければ Go を呼ばない", async () => {
    const res = await createTagAction({ name: "", slug: "Go Lang" });
    expect(res).toMatchObject({
      isSuccess: false,
      error: { code: "VALIDATION_ERROR" },
    });
    expect(api.createTag).not.toHaveBeenCalled();
  });

  it("重複は再検証しない", async () => {
    api.createTag.mockResolvedValue(
      err("CONFLICT", "x", { details: [{ field: "slug", message: "m" }] }),
    );
    const res = await createTagAction({ name: "Go", slug: "go" });
    expect(res.isSuccess).toBe(false);
    expect(updateTag).not.toHaveBeenCalled();
  });
});
