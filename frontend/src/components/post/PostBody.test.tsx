import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import PostBody from "./PostBody";

describe("PostBody", () => {
  it("Go が変換した HTML をそのまま表示する", () => {
    const { container } = render(
      <PostBody html={'<h2 id="h-a">見出し</h2><p>本文</p>'} />,
    );
    expect(container.querySelector(".post-body h2#h-a")).toHaveTextContent(
      "見出し",
    );
    expect(container.querySelector(".post-body p")).toHaveTextContent("本文");
  });
});
