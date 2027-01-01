"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { FormProvider, useForm, useWatch } from "react-hook-form";
import { createPostAction, updatePostAction } from "@/actions/posts";
import ConfirmDialog from "@/components/ConfirmDialog";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import type { AdminPost, AdminTag } from "@/types/adminPost";
import type { ErrorResult } from "@/types/result";
import { earliestScheduleDate } from "@/utils/jst";
import { useUnsavedChangesWarning } from "../hooks/useUnsavedChangesWarning";
import {
  postFormSchema,
  type PostFormField,
  type PostFormValues,
} from "../schemas/postFormSchema";
import DeletePostButton from "./DeletePostButton";
import PostFields from "./PostFields";
import { EMPTY_POST_FORM, toFormValues } from "./postFormValues";
import PublishSettings from "./PublishSettings";
import { submitLabel } from "./statusOptions";
import TagSelector from "./TagSelector";

type Props = {
  // 編集のときは記事、新規作成のときは null
  post: AdminPost | null;
  tags: AdminTag[];
  publishTime: string;
};

type Message = { kind: "success" | "error"; text: string };

const FIELDS = new Set<string>(Object.keys(EMPTY_POST_FORM));

// A-03 / A-04 記事の作成・編集フォーム（React Hook Form + zod。保存は Server Action）
export default function PostEditor({
  post: initialPost,
  tags,
  publishTime,
}: Props) {
  const router = useRouter();
  const [post, setPost] = useState(initialPost);
  const [message, setMessage] = useState<Message>();
  const [confirming, setConfirming] = useState<PostFormValues | null>(null);
  const [isPending, startTransition] = useTransition();
  const [minScheduleDate] = useState(() =>
    earliestScheduleDate(new Date(), publishTime),
  );

  const form = useForm<PostFormValues>({
    resolver: zodResolver(postFormSchema),
    defaultValues: initialPost ? toFormValues(initialPost) : EMPTY_POST_FORM,
  });
  const status = useWatch({ control: form.control, name: "status" });
  useUnsavedChangesWarning(form.formState.isDirty && !isPending);

  function showError(error: ErrorResult["error"]) {
    for (const d of error.details ?? []) {
      if (FIELDS.has(d.field))
        form.setError(d.field as PostFormField, { message: d.message });
    }
    setMessage({ kind: "error", text: error.message });
  }

  function save(values: PostFormValues) {
    setMessage(undefined);
    startTransition(async () => {
      if (post === null) {
        const res = await createPostAction(values);
        if (!res.isSuccess) return showError(res.error);
        form.reset(toFormValues(res.data)); // 移動の前に「未保存」の状態を消す
        router.push(`/admin/posts/${res.data.id}/edit`);
        return;
      }
      const res = await updatePostAction(post.id, values, post.updated_at);
      if (!res.isSuccess) return showError(res.error);
      setPost(res.data);
      form.reset(toFormValues(res.data));
      setMessage({ kind: "success", text: "保存しました" });
      router.refresh();
    });
  }

  // 公開中の記事を非公開・下書きにするときは確認する（設計/03 A-04）
  const onValid = (values: PostFormValues) => {
    if (
      post?.is_visible &&
      (values.status === "private" || values.status === "draft")
    ) {
      setConfirming(values);
      return;
    }
    save(values);
  };

  return (
    <FormProvider {...form}>
      <form
        onSubmit={form.handleSubmit(onValid)}
        className="flex max-w-3xl flex-col gap-6"
        noValidate
      >
        {message && (
          <Alert
            variant={message.kind === "error" ? "destructive" : "default"}
            role={message.kind === "error" ? "alert" : "status"}
          >
            <AlertDescription>{message.text}</AlertDescription>
          </Alert>
        )}
        <PostFields />
        <TagSelector tags={tags} />
        <PublishSettings
          currentStatus={post?.status ?? null}
          publishTime={publishTime}
          minScheduleDate={minScheduleDate}
        />
        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" disabled={isPending}>
            {isPending ? "保存中…" : submitLabel(status, post?.status ?? null)}
          </Button>
          {post && (
            <DeletePostButton
              id={post.id}
              title={post.title}
              disabled={isPending}
            />
          )}
        </div>
      </form>
      <ConfirmDialog
        open={confirming !== null}
        onOpenChange={(open) => !open && setConfirming(null)}
        title="公開ページから見えなくなります"
        description="この記事は公開中です。保存すると公開ページから見えなくなります。よろしいですか？"
        confirmLabel="保存する"
        destructive
        onConfirm={() => confirming && save(confirming)}
      />
    </FormProvider>
  );
}
