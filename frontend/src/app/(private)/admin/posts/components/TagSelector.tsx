"use client";

import Link from "next/link";
import { useFormContext } from "react-hook-form";
import type { AdminTag } from "@/types/adminPost";
import type { PostFormValues } from "../schemas/postFormSchema";
import FieldError from "./FieldError";

// タグの選択（既存のタグから選ぶ。新しいタグはタグ管理で作る）
export default function TagSelector({ tags }: { tags: AdminTag[] }) {
  const {
    register,
    formState: { errors },
  } = useFormContext<PostFormValues>();
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="text-sm font-medium">タグ</legend>
      {tags.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          タグがありません。
          <Link href="/admin/tags" className="underline">
            タグ管理
          </Link>
          で作れます。
        </p>
      ) : (
        <div className="flex flex-wrap gap-3">
          {tags.map((t) => (
            <label key={t.id} className="flex items-center gap-1.5 text-sm">
              <input type="checkbox" value={t.id} {...register("tag_ids")} />
              {t.name}
            </label>
          ))}
        </div>
      )}
      <FieldError id="tag_ids-error" message={errors.tag_ids?.message} />
    </fieldset>
  );
}
