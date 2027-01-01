import { beforeEach, describe, expect, it, vi } from "vitest";
import type { PostFormValues } from "@/app/(private)/admin/posts/schemas/postFormSchema";
import { err, ok } from "@/types/result";

const updateTag = vi.fn();
vi.mock("next/cache", () => ({ updateTag: (t: string) => updateTag(t) }));
const redirect = vi.fn((url: string) => {
  throw new Error(`NEXT_REDIRECT ${url}`);
});
vi.mock("next/navigation", () => ({ redirect: (u: string) => redirect(u) }));
let token: string | undefined = "tok";
vi.mock("@/lib/session", () => ({ getSessionToken: async () => token }));
const api = {
  createPost: vi.fn(),
  updatePost: vi.fn(),
  changePostStatus: vi.fn(),
  deletePost: vi.fn(),
};
vi.mock("@/apis/adminPosts.server", () => ({
  createPost: (...a: unknown[]) => api.createPost(...a),
  updatePost: (...a: unknown[]) => api.updatePost(...a),
  changePostStatus: (...a: unknown[]) => api.changePostStatus(...a),
  deletePost: (...a: unknown[]) => api.deletePost(...a),
}));

const {
  changePostStatusAction,
  createPostAction,
  deletePostAction,
  updatePostAction,
} = await import("./posts");

const values: PostFormValues = {
  title: "タイトル",
  slug: "new-slug",
  excerpt: "",
  body_markdown: "本文",
  tag_ids: ["t1"],
  has_promotion: true,
  status: "published",
  scheduled_date: "2027-01-01",
  published_at: "2027-01-01T09:00",
};

const tags = () => updateTag.mock.calls.map((c) => c[0]).sort();

describe("記事の Server Action", () => {
  beforeEach(() => {
    updateTag.mockReset();
    Object.values(api).forEach((f) => f.mockReset());
    token = "tok";
  });

  it("作成: 送る値（JST → UTC、予約日は使わない）と再検証するタグ", async () => {
    api.createPost.mockResolvedValue(ok({ id: "1", slug: "new-slug" }));
    const res = await createPostAction(values);
    expect(res.isSuccess).toBe(true);
    expect(api.createPost).toHaveBeenCalledWith("tok", {
      title: "タイトル",
      slug: "new-slug",
      excerpt: "",
      body_markdown: "本文",
      cover_media_id: null,
      status: "published",
      published_at: "2027-01-01T00:00:00.000Z",
      scheduled_date: null,
      has_promotion: true,
      tag_ids: ["t1"],
    });
    expect(tags()).toEqual(["posts", "tags"]);
  });

  it("予約は published_at を送らず scheduled_date を送る", async () => {
    api.createPost.mockResolvedValue(ok({ id: "1" }));
    await createPostAction({ ...values, status: "scheduled" });
    expect(api.createPost.mock.calls[0][1]).toMatchObject({
      published_at: null,
      scheduled_date: "2027-01-01",
    });
  });

  it("入力が正しくなければ Go を呼ばず、キャッシュも再検証しない", async () => {
    const res = await createPostAction({ ...values, slug: "Bad Slug" });
    expect(res).toMatchObject({
      isSuccess: false,
      error: { code: "VALIDATION_ERROR" },
    });
    expect(api.createPost).not.toHaveBeenCalled();
    expect(updateTag).not.toHaveBeenCalled();
  });

  it("更新: 旧 slug と新 slug の記事詳細も再検証する。updated_at を送る", async () => {
    api.updatePost.mockResolvedValue(
      ok({
        post: { id: "1", slug: "new-slug" },
        previous_slug: "old-slug",
        was_visible: true,
        is_visible: true,
      }),
    );
    await updatePostAction("1", values, "2026-12-25T00:00:00Z");
    expect(api.updatePost.mock.calls[0][2]).toMatchObject({
      updated_at: "2026-12-25T00:00:00Z",
    });
    expect(tags()).toEqual(["post:new-slug", "post:old-slug", "posts", "tags"]);
  });

  it("更新の 409（別の画面で更新済み）は再読み込みを促す", async () => {
    api.updatePost.mockResolvedValue(err("CONFLICT", "x", { statusCode: 409 }));
    const res = await updatePostAction("1", values, "2026-12-25T00:00:00Z");
    expect(res).toMatchObject({
      isSuccess: false,
      error: { message: expect.stringContaining("ほかの画面で更新") },
    });
    expect(updateTag).not.toHaveBeenCalled();
  });

  it("slug の重複の 409", async () => {
    api.createPost.mockResolvedValue(
      err("CONFLICT", "x", {
        details: [{ field: "slug", message: "すでに使われています" }],
      }),
    );
    const res = await createPostAction(values);
    expect(res).toMatchObject({
      isSuccess: false,
      error: { message: expect.stringContaining("重複") },
    });
  });

  it.each([
    [true, false, ["post:a", "posts", "tags"]],
    [false, true, ["post:a", "posts", "tags"]],
    [false, false, []],
  ])(
    "ステータス変更: was_visible=%s is_visible=%s → %j",
    async (was, is, want) => {
      api.changePostStatus.mockResolvedValue(
        ok({ slug: "a", status: "private", was_visible: was, is_visible: is }),
      );
      await changePostStatusAction("1", "private", "2026-12-25T00:00:00Z");
      expect(tags()).toEqual(want);
    },
  );

  it("削除: 記事詳細も再検証する", async () => {
    api.deletePost.mockResolvedValue(
      ok({ id: "1", slug: "a", was_visible: true }),
    );
    await deletePostAction("1");
    expect(tags()).toEqual(["post:a", "posts", "tags"]);
  });

  it("ログインしていなければログイン画面へ", async () => {
    token = undefined;
    await expect(deletePostAction("1")).rejects.toThrow(
      "NEXT_REDIRECT /admin/login",
    );
    expect(api.deletePost).not.toHaveBeenCalled();
  });

  it("Go がセッションを認めなければログイン画面へ", async () => {
    api.deletePost.mockResolvedValue(err("UNAUTHENTICATED", "x"));
    await expect(deletePostAction("1")).rejects.toThrow(
      "NEXT_REDIRECT /admin/login",
    );
  });
});
