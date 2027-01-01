import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { PublicPostSummary } from "@/types/post";
import PostCard from "./PostCard";

const post: PublicPostSummary = {
  id: "1",
  slug: "hello-world",
  title: "はじめての投稿",
  excerpt: "ブログを始めました。",
  cover_image_url: null,
  published_at: "2026-12-24T22:00:00Z",
  has_promotion: false,
  tags: [{ name: "Go", slug: "go" }],
};

describe("PostCard", () => {
  it("タイトル・公開日（JST）・概要・タグを表示する", () => {
    render(<PostCard post={post} />);
    expect(
      screen.getByRole("link", { name: "はじめての投稿" }),
    ).toHaveAttribute("href", "/posts/hello-world");
    expect(screen.getByText("2026/12/25")).toHaveAttribute(
      "datetime",
      "2026-12-25",
    );
    expect(screen.getByText("ブログを始めました。")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "#Go" })).toHaveAttribute(
      "href",
      "/tags/go",
    );
    expect(screen.queryByText("PR")).not.toBeInTheDocument();
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
  });

  it("プロモーションを含む記事には PR を表示する", () => {
    render(<PostCard post={{ ...post, has_promotion: true }} />);
    expect(screen.getByText("PR")).toBeInTheDocument();
  });

  it("アイキャッチ画像があれば表示する", () => {
    const { container } = render(
      <PostCard
        post={{ ...post, cover_image_url: "https://media.example.com/a.webp" }}
      />,
    );
    expect(container.querySelector("img")).toHaveAttribute(
      "src",
      "https://media.example.com/a.webp",
    );
  });
});
