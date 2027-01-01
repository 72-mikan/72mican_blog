import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LoginState } from "../actions/loginState";

const loginAction =
  vi.fn<(prev: LoginState, data: FormData) => Promise<LoginState>>();
vi.mock("../actions/loginAction", () => ({
  loginAction: (prev: LoginState, data: FormData) => loginAction(prev, data),
}));
const reset = vi.fn();
// Turnstile は外部のスクリプトを読み込むので、テストでは「確認が済んだ」状態をすぐに返す
vi.mock("@marsidev/react-turnstile", async () => {
  const React = await import("react");
  return {
    Turnstile: React.forwardRef(function Turnstile(
      props: { onSuccess: (t: string) => void },
      ref: React.Ref<{ reset: () => void }>,
    ) {
      React.useImperativeHandle(ref, () => ({ reset }));
      React.useEffect(() => props.onSuccess("turnstile-ok"), [props]);
      return null;
    }),
  };
});

const { default: LoginForm } = await import("./LoginForm");

function fill(code = "123456") {
  fireEvent.change(screen.getByLabelText("メールアドレス"), {
    target: { value: "admin@example.com" },
  });
  fireEvent.change(screen.getByLabelText("パスワード"), {
    target: { value: "password" },
  });
  fireEvent.change(screen.getByLabelText("認証コード"), {
    target: { value: code },
  });
}

describe("LoginForm", () => {
  beforeEach(() => {
    loginAction.mockReset();
    reset.mockClear();
  });

  it("入力と Turnstile のトークンを Server Action に送る", async () => {
    loginAction.mockResolvedValue({ status: "idle" });
    render(<LoginForm turnstileSiteKey="key" />);
    fill();
    fireEvent.click(screen.getByRole("button", { name: "ログイン" }));
    await waitFor(() => expect(loginAction).toHaveBeenCalled());
    const data = loginAction.mock.calls[0][1];
    expect(Object.fromEntries(data)).toEqual({
      email: "admin@example.com",
      password: "password",
      totp_code: "123456",
      turnstile_token: "turnstile-ok",
    });
  });

  it("認証コードは数字だけ受け付ける", () => {
    render(<LoginForm turnstileSiteKey="key" />);
    fireEvent.change(screen.getByLabelText("認証コード"), {
      target: { value: "12a3" },
    });
    expect(screen.getByLabelText("認証コード")).toHaveValue("123");
  });

  it("失敗したらメッセージを出し、認証コードを空にして Turnstile をやり直す。パスワードは残す", async () => {
    loginAction.mockResolvedValue({
      status: "error",
      message: "メールアドレス、パスワード、または認証コードが正しくありません",
      email: "admin@example.com",
    });
    render(<LoginForm turnstileSiteKey="key" />);
    fill();
    fireEvent.click(screen.getByRole("button", { name: "ログイン" }));
    expect(
      await screen.findByText(
        "メールアドレス、パスワード、または認証コードが正しくありません",
      ),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("認証コード")).toHaveValue("");
    expect(screen.getByLabelText("パスワード")).toHaveValue("password");
    expect(reset).toHaveBeenCalled();
  });

  it("項目ごとのエラーを各項目の下に出す", async () => {
    loginAction.mockResolvedValue({
      status: "error",
      message: "入力内容を確認してください",
      fieldErrors: { totp_code: "認証コード（数字 6 桁）を入力してください" },
    });
    render(<LoginForm turnstileSiteKey="key" />);
    fill("1");
    fireEvent.click(screen.getByRole("button", { name: "ログイン" }));
    expect(
      await screen.findByText("認証コード（数字 6 桁）を入力してください"),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("認証コード")).toHaveAttribute(
      "aria-invalid",
      "true",
    );
  });
});
