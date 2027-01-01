import { z } from "zod";
import { SLUG_PATTERN } from "@/utils/slug";

// タグの追加・編集（設計/03 A-05）
export const tagSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "タグ名を入力してください")
    .max(50, "50 文字以内で入力してください"),
  slug: z
    .string()
    .trim()
    .min(1, "スラッグを入力してください")
    .max(50, "50 文字以内で入力してください")
    .regex(SLUG_PATTERN, "半角英小文字・数字・ハイフンで入力してください"),
});

export type TagValues = z.infer<typeof tagSchema>;
