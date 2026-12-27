import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import Home from "./page";

describe("トップページ（仮）", () => {
  it("サイト名を表示する", () => {
    render(<Home />);
    expect(
      screen.getByRole("heading", { level: 1, name: "72mican blog" }),
    ).toBeInTheDocument();
  });
});
