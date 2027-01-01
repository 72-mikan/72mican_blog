"use server";

import { redirect } from "next/navigation";
import { login } from "@/apis/auth.server";
import { getClientIp } from "@/lib/clientIp";
import { setSessionCookie } from "@/lib/session";
import { loginSchema } from "@/schemas/loginSchema";
import { INVALID_CREDENTIALS_MESSAGE, type LoginState } from "./loginState";

// ログインの Server Action。誰でも呼べる公開エンドポイントなので、入力をここでも検証し、判定は Go に任せる
export async function loginAction(
  _prev: LoginState,
  formData: FormData,
): Promise<LoginState> {
  const raw = {
    email: String(formData.get("email") ?? ""),
    password: String(formData.get("password") ?? ""),
    totp_code: String(formData.get("totp_code") ?? ""),
    turnstile_token: String(formData.get("turnstile_token") ?? ""),
  };
  const parsed = loginSchema.safeParse(raw);
  if (!parsed.success) {
    const fieldErrors: LoginState["fieldErrors"] = {};
    for (const issue of parsed.error.issues) {
      const key = issue.path[0] as keyof NonNullable<LoginState["fieldErrors"]>;
      fieldErrors[key] ??= issue.message;
    }
    return {
      status: "error",
      message: "入力内容を確認してください",
      email: raw.email,
      fieldErrors,
    };
  }

  const res = await login(parsed.data, await getClientIp());
  if (!res.isSuccess) {
    const message =
      res.error.code === "INVALID_CREDENTIALS"
        ? INVALID_CREDENTIALS_MESSAGE
        : res.error.code === "TOO_MANY_REQUESTS"
          ? "ログインの失敗が続いたため、しばらくログインできません。時間をおいて再度お試しください"
          : res.error.code === "VALIDATION_ERROR"
            ? "ロボットでないことの確認に失敗しました。もう一度お試しください"
            : "ログインできませんでした。時間をおいて再度お試しください";
    return { status: "error", message, email: parsed.data.email };
  }

  await setSessionCookie(res.data.session_token, new Date(res.data.expires_at));
  redirect("/admin");
}
