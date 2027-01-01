"use client";

import { useFormContext } from "react-hook-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { slugify } from "@/utils/slugify";
import type { PostFormValues } from "../schemas/postFormSchema";
import FieldError from "./FieldError";

// タイトル・スラッグ・概要・本文・プロモーション
export default function PostFields() {
  const {
    register,
    getValues,
    setValue,
    formState: { errors },
  } = useFormContext<PostFormValues>();

  const invalid = (name: keyof PostFormValues) =>
    errors[name]
      ? { "aria-invalid": true, "aria-describedby": `${name}-error` }
      : {};

  return (
    <>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="title">タイトル</Label>
        <Input
          id="title"
          maxLength={200}
          {...register("title")}
          {...invalid("title")}
        />
        <FieldError id="title-error" message={errors.title?.message} />
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="slug">スラッグ（URL）</Label>
        <div className="flex gap-2">
          <Input
            id="slug"
            maxLength={200}
            placeholder="hello-world"
            {...register("slug")}
            {...invalid("slug")}
          />
          <Button
            type="button"
            variant="outline"
            onClick={() =>
              setValue("slug", slugify(getValues("title")), {
                shouldDirty: true,
                shouldValidate: true,
              })
            }
          >
            タイトルから作る
          </Button>
        </div>
        <FieldError id="slug-error" message={errors.slug?.message} />
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="excerpt">概要（空なら本文の先頭から作ります）</Label>
        <Textarea
          id="excerpt"
          rows={2}
          maxLength={300}
          {...register("excerpt")}
          {...invalid("excerpt")}
        />
        <FieldError id="excerpt-error" message={errors.excerpt?.message} />
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="body_markdown">本文（Markdown）</Label>
        <Textarea
          id="body_markdown"
          rows={20}
          className="font-mono text-sm"
          {...register("body_markdown")}
          {...invalid("body_markdown")}
        />
        <FieldError
          id="body_markdown-error"
          message={errors.body_markdown?.message}
        />
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input type="checkbox" {...register("has_promotion")} />
        プロモーション（広告・アフィリエイトリンク）を含む
      </label>
    </>
  );
}
