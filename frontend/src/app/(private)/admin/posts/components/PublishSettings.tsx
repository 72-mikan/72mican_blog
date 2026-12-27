"use client";

import { useFormContext, useWatch } from "react-hook-form";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { PostStatus } from "@/types/adminPost";
import type { PostFormValues } from "../schemas/postFormSchema";
import FieldError from "./FieldError";
import { optionLabel, statusOptions } from "./statusOptions";

type Props = {
  currentStatus: PostStatus | null;
  publishTime: string;
  minScheduleDate: string;
};

// 公開設定（ステータス・予約日・公開日時）
export default function PublishSettings({
  currentStatus,
  publishTime,
  minScheduleDate,
}: Props) {
  const {
    register,
    formState: { errors },
  } = useFormContext<PostFormValues>();
  const status = useWatch<PostFormValues, "status">({ name: "status" });

  return (
    <fieldset className="flex flex-col gap-3 rounded-lg border p-4">
      <legend className="px-1 text-sm font-medium">公開設定</legend>
      <div
        className="flex flex-wrap gap-4"
        role="radiogroup"
        aria-label="公開設定"
      >
        {statusOptions(currentStatus).map((s) => (
          <label key={s} className="flex items-center gap-1.5 text-sm">
            <input type="radio" value={s} {...register("status")} />
            {optionLabel(s, currentStatus)}
          </label>
        ))}
      </div>
      {status === "scheduled" ? (
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="scheduled_date">公開日</Label>
          <div className="flex flex-wrap items-center gap-2">
            <Input
              id="scheduled_date"
              type="date"
              min={minScheduleDate}
              className="w-44"
              aria-invalid={errors.scheduled_date ? true : undefined}
              aria-describedby="scheduled-help"
              {...register("scheduled_date")}
            />
            <span id="scheduled-help" className="text-sm text-muted-foreground">
              この日の {publishTime} に公開されます
            </span>
          </div>
          <FieldError
            id="scheduled_date-error"
            message={errors.scheduled_date?.message}
          />
        </div>
      ) : (
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="published_at">公開日時（日本時間）</Label>
          <Input
            id="published_at"
            type="datetime-local"
            className="w-56"
            aria-invalid={errors.published_at ? true : undefined}
            aria-describedby="published-help"
            {...register("published_at")}
          />
          <span id="published-help" className="text-xs text-muted-foreground">
            「今すぐ公開」で空なら現在時刻。過去の日時も指定できます
          </span>
          <FieldError
            id="published_at-error"
            message={errors.published_at?.message}
          />
        </div>
      )}
    </fieldset>
  );
}
