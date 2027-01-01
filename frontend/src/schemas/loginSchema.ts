import { z } from "zod";

// ログインの入力（設計/03 A-01）。Server Action とフォームの両方で使う
export const loginSchema = z.object({
  email: z
    .string()
    .trim()
    .min(1, "メールアドレスを入力してください")
    .max(254, "メールアドレスが長すぎます")
    .pipe(z.email("メールアドレスの形式が正しくありません")),
  password: z
    .string()
    .min(1, "パスワードを入力してください")
    .max(128, "パスワードが長すぎます"),
  totp_code: z
    .string()
    .trim()
    .regex(/^[0-9]{6}$/, "認証コード（数字 6 桁）を入力してください"),
  turnstile_token: z
    .string()
    .min(1, "ロボットでないことの確認が終わるまでお待ちください"),
});

export type LoginValues = z.infer<typeof loginSchema>;
