export type LoginState = {
  status: "idle" | "error";
  message?: string;
  // 失敗した入力を戻す（パスワード・認証コードは戻さない）
  email?: string;
  fieldErrors?: Partial<
    Record<"email" | "password" | "totp_code" | "turnstile_token", string>
  >;
};

export const initialLoginState: LoginState = { status: "idle" };

// どの項目が違ったかは教えない（設計/03 A-01）
export const INVALID_CREDENTIALS_MESSAGE =
  "メールアドレス、パスワード、または認証コードが正しくありません";
