import { z } from "zod";
import { POST_STATUSES } from "@/types/adminPost";
import { SLUG_PATTERN } from "@/utils/slug";

// 記事の作成・編集フォーム（設計/03 A-03・A-04、設計/06 API-M03）。Server Action でも同じスキーマで検証する。
// published_at は datetime-local の値（JST）。送るときに UTC にする
export const postFormSchema = z
  .object({
    title: z
      .string()
      .trim()
      .min(1, "タイトルを入力してください")
      .max(200, "200 文字以内で入力してください"),
    slug: z
      .string()
      .trim()
      .min(1, "スラッグを入力してください")
      .max(200, "200 文字以内で入力してください")
      .regex(
        SLUG_PATTERN,
        "半角英小文字・数字・ハイフンで入力してください（例: hello-world）",
      ),
    excerpt: z.string().trim().max(300, "300 文字以内で入力してください"),
    body_markdown: z
      .string()
      .min(1, "本文を入力してください")
      .max(100_000, "100,000 文字以内で入力してください"),
    tag_ids: z.array(z.string()).max(10, "タグは 10 個までです"),
    has_promotion: z.boolean(),
    status: z.enum(POST_STATUSES),
    scheduled_date: z.string(),
    published_at: z.string(),
  })
  .superRefine((v, ctx) => {
    if (
      v.status === "scheduled" &&
      !/^\d{4}-\d{2}-\d{2}$/.test(v.scheduled_date)
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["scheduled_date"],
        message: "公開日を選んでください",
      });
    }
    if (
      v.status !== "scheduled" &&
      v.published_at &&
      !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(v.published_at)
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["published_at"],
        message: "日時の形式が正しくありません",
      });
    }
  });

export type PostFormValues = z.infer<typeof postFormSchema>;
export type PostFormField = keyof PostFormValues;
