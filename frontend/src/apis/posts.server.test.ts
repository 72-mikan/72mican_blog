import { beforeEach, describe, expect, it, vi } from "vitest";
import { ok } from "@/types/result";

const request = vi.fn();
vi.mock("@/lib/request", () => ({
  request: (...a: unknown[]) => request(...a),
}));

const { fetchPublicPosts, loadPublicPost } = await import("./posts.server");

describe("loadPublicPost", () => {
  beforeEach(() => request.mockReset());

  it("形式の違う slug は Go を呼ばずに NOT_FOUND", async () => {
    const res = await loadPublicPost("../admin");
    expect(res).toMatchObject({
      isSuccess: false,
      error: { code: "NOT_FOUND" },
    });
    expect(request).not.toHaveBeenCalled();
  });

  it("公開中の slug 一覧にない slug は記事詳細を呼ばない", async () => {
    request.mockResolvedValueOnce(ok({ data: [{ slug: "hello" }] }));
    const res = await loadPublicPost("draft-post");
    expect(res).toMatchObject({
      isSuccess: false,
      error: { code: "NOT_FOUND" },
    });
    expect(request).toHaveBeenCalledTimes(1);
    expect(request.mock.calls[0][0]).toBe("/api/v1/feed");
  });

  it("一覧にある slug は記事詳細を取得する（キャッシュタグつき）", async () => {
    request.mockResolvedValueOnce(ok({ data: [{ slug: "hello" }] }));
    request.mockResolvedValueOnce(ok({ data: { slug: "hello", title: "t" } }));
    const res = await loadPublicPost("hello");
    expect(res).toEqual({
      isSuccess: true,
      data: { slug: "hello", title: "t" },
    });
    expect(request.mock.calls[1][0]).toBe("/api/v1/posts/hello");
    expect(request.mock.calls[1][1]).toMatchObject({
      cache: "force-cache",
      next: { tags: ["post:hello", "post-details"] },
    });
  });
});

describe("fetchPublicPosts", () => {
  beforeEach(() => request.mockReset());

  it("posts タグと保険の再検証間隔を付ける", async () => {
    request.mockResolvedValue(ok({ data: [], meta: {} }));
    await fetchPublicPosts(2, "go");
    expect(request).toHaveBeenCalledWith("/api/v1/posts?page=2&tag=go", {
      cache: "force-cache",
      next: { tags: ["posts"], revalidate: 3600 },
    });
  });
});
