import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import Pagination from "./Pagination";

const hrefFor = (p: number) => (p === 1 ? "/" : `/page/${p}`);

describe("Pagination", () => {
  it("1 ページしかなければ何も出さない", () => {
    const { container } = render(
      <Pagination page={1} totalPages={1} hrefFor={hrefFor} />,
    );
    expect(container).toBeEmptyDOMElement();
  });

  it("前へ・次へ・ページ番号。今のページはリンクにしない", () => {
    render(<Pagination page={2} totalPages={3} hrefFor={hrefFor} />);
    expect(screen.getByRole("link", { name: "前へ" })).toHaveAttribute(
      "href",
      "/",
    );
    expect(screen.getByRole("link", { name: "次へ" })).toHaveAttribute(
      "href",
      "/page/3",
    );
    expect(screen.getByText("2")).toHaveAttribute("aria-current", "page");
    expect(screen.getByRole("link", { name: "1" })).toHaveAttribute(
      "href",
      "/",
    );
  });

  it("最初のページに前へ、最後のページに次へは出さない", () => {
    const { rerender } = render(
      <Pagination page={1} totalPages={2} hrefFor={hrefFor} />,
    );
    expect(
      screen.queryByRole("link", { name: "前へ" }),
    ).not.toBeInTheDocument();
    rerender(<Pagination page={2} totalPages={2} hrefFor={hrefFor} />);
    expect(
      screen.queryByRole("link", { name: "次へ" }),
    ).not.toBeInTheDocument();
  });
});
