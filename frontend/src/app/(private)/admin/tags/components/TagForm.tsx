"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { tagSchema, type TagValues } from "@/schemas/tagSchema";
import type { Result } from "@/types/result";
import { slugify } from "@/utils/slugify";

type Props = {
  // 編集のときは今の値
  initial?: TagValues;
  submitLabel: string;
  onSubmit: (values: TagValues) => Promise<Result<unknown>>;
  onDone?: () => void;
  onCancel?: () => void;
  idPrefix: string;
};

// タグの追加・編集フォーム
export default function TagForm({
  initial,
  submitLabel,
  onSubmit,
  onDone,
  onCancel,
  idPrefix,
}: Props) {
  const [error, setError] = useState<string>();
  const [isPending, startTransition] = useTransition();
  const form = useForm<TagValues>({
    resolver: zodResolver(tagSchema),
    defaultValues: initial ?? { name: "", slug: "" },
  });
  const { errors } = form.formState;

  const submit = form.handleSubmit((values) => {
    setError(undefined);
    startTransition(async () => {
      const res = await onSubmit(values);
      if (!res.isSuccess) {
        for (const d of res.error.details ?? []) {
          if (d.field === "name" || d.field === "slug")
            form.setError(d.field, { message: d.message });
        }
        setError(res.error.message);
        return;
      }
      if (!initial) form.reset({ name: "", slug: "" });
      onDone?.();
    });
  });

  return (
    <form
      onSubmit={submit}
      className="flex flex-wrap items-start gap-3"
      noValidate
    >
      <div className="flex flex-col gap-1">
        <Label htmlFor={`${idPrefix}-name`}>タグ名</Label>
        <Input
          id={`${idPrefix}-name`}
          maxLength={50}
          className="w-48"
          aria-invalid={errors.name ? true : undefined}
          {...form.register("name", {
            onBlur: () => {
              if (!form.getValues("slug"))
                form.setValue("slug", slugify(form.getValues("name")));
            },
          })}
        />
        {errors.name && (
          <p className="text-xs text-destructive">{errors.name.message}</p>
        )}
      </div>
      <div className="flex flex-col gap-1">
        <Label htmlFor={`${idPrefix}-slug`}>スラッグ</Label>
        <Input
          id={`${idPrefix}-slug`}
          maxLength={50}
          className="w-48"
          aria-invalid={errors.slug ? true : undefined}
          {...form.register("slug")}
        />
        {errors.slug && (
          <p className="text-xs text-destructive">{errors.slug.message}</p>
        )}
      </div>
      <div className="flex gap-2 pt-5">
        <Button type="submit" disabled={isPending}>
          {submitLabel}
        </Button>
        {onCancel && (
          <Button type="button" variant="outline" onClick={onCancel}>
            キャンセル
          </Button>
        )}
      </div>
      {error && (
        <p role="alert" className="w-full text-sm text-destructive">
          {error}
        </p>
      )}
    </form>
  );
}
