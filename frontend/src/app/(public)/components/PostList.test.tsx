import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { err, ok } from "@/types/result";
import type { PublicPostList } from "@/types/post";

const fetchPublicPosts = vi.fn();
vi.mock("@/apis/posts.server", () => ({
  fetchPublicPosts: (...a: unknown[]) => fetchPublicPosts(...a),
}));
const notFound = vi.fn(() => {
  throw new Error("NEXT_NOT_FOUND");
});
vi.mock("next/navigation", () => ({ notFound: () => notFound() }));

const { default: PostList } = await import("./PostList");

const list = (total_pages: number, n = 1): PublicPostList => ({
  data: Array.from({ length: n }, (_, i) => ({
    id: String(i),
    slug: `post-${i}`,
    title: `記事 ${i}`,
    excerpt: "",
    cover_image_url: null,
    published_at: "2026-12-25T00:00:00Z",
    has_promotion: false,
    tags: [],
  })),
  meta: { page: 1, per_page: 10, total: n, total_pages },
});

const hrefFor = (p: number) => `/page/${p}`;

describe("PostList", () => {
  beforeEach(() => {
    fetchPublicPosts.mockReset();
    notFound.mockClear();
  });

  it("記事を並べる", async () => {
    fetchPublicPosts.mockResolvedValue(ok(list(1, 2)));
    render(await PostList({ page: 1, hrefFor }));
    expect(screen.getAllByRole("article")).toHaveLength(2);
    expect(fetchPublicPosts).toHaveBeenCalledWith(1, undefined);
  });

  it("記事がなければその旨を出す", async () => {
    fetchPublicPosts.mockResolvedValue(ok(list(0, 0)));
    render(await PostList({ page: 1, hrefFor }));
    expect(screen.getByText("まだ記事がありません。")).toBeInTheDocument();
  });

  it("範囲外のページは 404", async () => {
    fetchPublicPosts.mockResolvedValue(
      ok({
        ...list(1, 0),
        meta: { page: 5, per_page: 10, total: 3, total_pages: 1 },
      }),
    );
    await expect(PostList({ page: 5, hrefFor })).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("取得に失敗したら一部だけエラーを出す（Go のメッセージは出さない）", async () => {
    fetchPublicPosts.mockResolvedValue(
      err("INTERNAL_ERROR", "システムエラーが発生しました"),
    );
    render(await PostList({ page: 1, tagSlug: "go", hrefFor }));
    expect(screen.getByRole("alert")).toHaveTextContent(
      "記事を読み込めませんでした",
    );
    expect(fetchPublicPosts).toHaveBeenCalledWith(1, "go");
  });
});
