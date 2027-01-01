import { render, screen } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import { afterEach, describe, expect, it } from "vitest";
import AdminLink from "./AdminLink";

describe("AdminLink", () => {
  afterEach(() => {
    document.cookie = "admin_hint=; max-age=0";
  });

  it("目印の Cookie がなければ何も出さない", () => {
    const { container } = render(<AdminLink />);
    expect(container).toBeEmptyDOMElement();
  });

  it("目印の Cookie があれば管理画面へのリンクを出す", () => {
    document.cookie = "admin_hint=1";
    render(<AdminLink />);
    expect(screen.getByRole("link", { name: "管理画面" })).toHaveAttribute(
      "href",
      "/admin",
    );
  });

  it("サーバーで作る HTML には出さない（全員に同じ HTML を配信するため）", () => {
    document.cookie = "admin_hint=1";
    expect(renderToString(<AdminLink />)).toBe("");
  });
});
