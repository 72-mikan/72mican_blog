import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { AdminPost } from "@/types/adminPost";
import { err, ok } from "@/types/result";

const push = vi.fn();
const refresh = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ push, refresh }) }));
const actions = {
  createPostAction: vi.fn(),
  updatePostAction: vi.fn(),
  deletePostAction: vi.fn(),
};
vi.mock("@/actions/posts", () => ({
  createPostAction: (...a: unknown[]) => actions.createPostAction(...a),
  updatePostAction: (...a: unknown[]) => actions.updatePostAction(...a),
  deletePostAction: (...a: unknown[]) => actions.deletePostAction(...a),
}));

const { default: PostEditor } = await import("./PostEditor");

const tags = [{ id: "t1", name: "Go", slug: "go" }];
const post: AdminPost = {
  id: "p1",
  slug: "hello",
  title: "公開中の記事",
  excerpt: "",
  body_markdown: "本文",
  cover_media_id: null,
  cover_image_url: null,
  status: "published",
  published_at: "2026-12-24T22:00:00Z",
  scheduled_date: null,
  has_promotion: false,
  tags: [],
  is_visible: true,
  created_at: "2026-12-24T22:00:00Z",
  updated_at: "2026-12-25T00:00:00.123456Z",
};

describe("PostEditor", () => {
  beforeEach(() => {
    Object.values(actions).forEach((f) => f.mockReset());
    push.mockReset();
  });

  it("入力エラーを各項目の下に出し、保存しない", async () => {
    render(<PostEditor post={null} tags={tags} publishTime="07:00" />);
    fireEvent.change(screen.getByLabelText("スラッグ（URL）"), {
      target: { value: "Bad Slug" },
    });
    fireEvent.click(screen.getByRole("button", { name: "下書き保存" }));
    expect(
      await screen.findByText("タイトルを入力してください"),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/半角英小文字・数字・ハイフン/),
    ).toBeInTheDocument();
    expect(screen.getByText("本文を入力してください")).toBeInTheDocument();
    expect(screen.getByLabelText("タイトル")).toHaveAttribute(
      "aria-invalid",
      "true",
    );
    expect(actions.createPostAction).not.toHaveBeenCalled();
  });

  it("予約を選ぶと公開日の欄と公開時刻の案内を出し、予約日がなければエラー", async () => {
    render(<PostEditor post={null} tags={tags} publishTime="07:00" />);
    fireEvent.click(screen.getByLabelText("予約"));
    expect(
      await screen.findByText("この日の 07:00 に公開されます"),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "予約する" }),
    ).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText("タイトル"), {
      target: { value: "t" },
    });
    fireEvent.change(screen.getByLabelText("スラッグ（URL）"), {
      target: { value: "t" },
    });
    fireEvent.change(screen.getByLabelText("本文（Markdown）"), {
      target: { value: "b" },
    });
    fireEvent.click(screen.getByRole("button", { name: "予約する" }));
    expect(
      await screen.findByText("公開日を選んでください"),
    ).toBeInTheDocument();
  });

  it("作成に成功したら編集画面へ", async () => {
    actions.createPostAction.mockResolvedValue(
      ok({ ...post, id: "new1", status: "draft" }),
    );
    render(<PostEditor post={null} tags={tags} publishTime="07:00" />);
    fireEvent.change(screen.getByLabelText("タイトル"), {
      target: { value: "Hello World" },
    });
    fireEvent.click(screen.getByRole("button", { name: "タイトルから作る" }));
    expect(screen.getByLabelText("スラッグ（URL）")).toHaveValue("hello-world");
    fireEvent.change(screen.getByLabelText("本文（Markdown）"), {
      target: { value: "本文" },
    });
    fireEvent.click(screen.getByLabelText("Go"));
    fireEvent.click(screen.getByRole("button", { name: "下書き保存" }));
    await waitFor(() =>
      expect(push).toHaveBeenCalledWith("/admin/posts/new1/edit"),
    );
    expect(actions.createPostAction.mock.calls[0][0]).toMatchObject({
      slug: "hello-world",
      tag_ids: ["t1"],
      status: "draft",
    });
  });

  it("Go の入力エラー（項目つき）を項目の下に出す", async () => {
    actions.createPostAction.mockResolvedValue(
      err("CONFLICT", "スラッグ（または名前）がほかと重複しています", {
        details: [{ field: "slug", message: "すでに使われています" }],
      }),
    );
    render(<PostEditor post={null} tags={tags} publishTime="07:00" />);
    fireEvent.change(screen.getByLabelText("タイトル"), {
      target: { value: "t" },
    });
    fireEvent.change(screen.getByLabelText("スラッグ（URL）"), {
      target: { value: "taken" },
    });
    fireEvent.change(screen.getByLabelText("本文（Markdown）"), {
      target: { value: "b" },
    });
    fireEvent.click(screen.getByRole("button", { name: "下書き保存" }));
    expect(await screen.findByText("すでに使われています")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("重複しています");
  });

  it("公開中の記事を非公開にして保存するときは確認する。編集を始めたときの updated_at を送る", async () => {
    actions.updatePostAction.mockResolvedValue(
      ok({ ...post, status: "private", is_visible: false }),
    );
    render(<PostEditor post={post} tags={tags} publishTime="07:00" />);
    expect(screen.queryByLabelText("予約")).not.toBeInTheDocument(); // 公開 → 予約はできない
    fireEvent.click(screen.getByLabelText("非公開"));
    fireEvent.click(screen.getByRole("button", { name: "非公開で保存" }));
    expect(
      await screen.findByText("公開ページから見えなくなります"),
    ).toBeInTheDocument();
    expect(actions.updatePostAction).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "保存する" }));
    await waitFor(() => expect(actions.updatePostAction).toHaveBeenCalled());
    expect(actions.updatePostAction.mock.calls[0][2]).toBe(
      "2026-12-25T00:00:00.123456Z",
    );
    expect(await screen.findByText("保存しました")).toBeInTheDocument();
  });

  it("編集では公開日時を JST で表示する", () => {
    render(<PostEditor post={post} tags={tags} publishTime="07:00" />);
    expect(screen.getByLabelText("公開日時（日本時間）")).toHaveValue(
      "2026-12-25T07:00",
    );
  });
});
