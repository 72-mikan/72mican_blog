"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { changePostStatusAction, deletePostAction } from "@/actions/posts";
import ConfirmDialog from "@/components/ConfirmDialog";
import { Button, buttonVariants } from "@/components/ui/button";
import type { AdminPost, PostStatus } from "@/types/adminPost";

type Props = {
  post: Pick<
    AdminPost,
    "id" | "slug" | "title" | "status" | "updated_at" | "is_visible"
  >;
};

type Pending =
  { kind: "delete" } | { kind: "status"; status: PostStatus } | null;

// 一覧の行の操作（編集・削除・公開ページ・非公開にする・再公開する）。削除と公開の切替は確認ダイアログを出す
export default function PostRowActions({ post }: Props) {
  const router = useRouter();
  const [pending, setPending] = useState<Pending>(null);
  const [error, setError] = useState<string>();
  const [isPending, startTransition] = useTransition();

  function run() {
    const action = pending;
    if (!action) return;
    setError(undefined);
    startTransition(async () => {
      const res =
        action.kind === "delete"
          ? await deletePostAction(post.id)
          : await changePostStatusAction(
              post.id,
              action.status,
              post.updated_at,
            );
      if (!res.isSuccess) {
        setError(res.error.message);
        return;
      }
      router.refresh();
    });
  }

  const dialog =
    pending?.kind === "delete"
      ? {
          title: "記事を削除しますか？",
          description: `「${post.title}」を削除します。元に戻せません。`,
          confirmLabel: "削除する",
          destructive: true,
        }
      : pending?.status === "private"
        ? {
            title: "非公開にしますか？",
            description: `「${post.title}」が公開ページから見えなくなります。`,
            confirmLabel: "非公開にする",
            destructive: true,
          }
        : {
            title: "再公開しますか？",
            description: `「${post.title}」を元の公開日時で公開ページに表示します。`,
            confirmLabel: "再公開する",
            destructive: false,
          };

  return (
    <div className="flex flex-col items-end gap-1">
      <div className="flex flex-wrap justify-end gap-1">
        <Link
          href={`/admin/posts/${post.id}/edit`}
          className={buttonVariants({ size: "sm", variant: "outline" })}
        >
          編集
        </Link>
        {post.is_visible && (
          <a
            href={`/posts/${post.slug}`}
            target="_blank"
            rel="noopener"
            className={buttonVariants({ size: "sm", variant: "ghost" })}
          >
            公開ページ
          </a>
        )}
        {post.status === "published" && (
          <Button
            size="sm"
            variant="ghost"
            disabled={isPending}
            onClick={() => setPending({ kind: "status", status: "private" })}
          >
            非公開にする
          </Button>
        )}
        {post.status === "private" && (
          <Button
            size="sm"
            variant="ghost"
            disabled={isPending}
            onClick={() => setPending({ kind: "status", status: "published" })}
          >
            再公開する
          </Button>
        )}
        <Button
          size="sm"
          variant="destructive"
          disabled={isPending}
          onClick={() => setPending({ kind: "delete" })}
        >
          削除
        </Button>
      </div>
      {error && (
        <p role="alert" className="text-xs text-destructive">
          {error}
        </p>
      )}
      <ConfirmDialog
        open={pending !== null}
        onOpenChange={(open) => !open && setPending(null)}
        onConfirm={run}
        {...dialog}
      />
    </div>
  );
}
