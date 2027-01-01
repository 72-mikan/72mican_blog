"use client";

import { use } from "react";
import type { AdminPost, AdminTag } from "@/types/adminPost";
import type { Result } from "@/types/result";
import PostEditor from "./PostEditor";

type Props = {
  postPromise: Promise<Result<AdminPost>> | null;
  tagsPromise: Promise<Result<AdminTag[]>>;
  publishTime: string;
};

// page.tsx で作った Promise を use() で受け取る（設計/08 §2 の③）
export default function PostEditorLoader({
  postPromise,
  tagsPromise,
  publishTime,
}: Props) {
  const post = postPromise ? use(postPromise) : null;
  const tags = use(tagsPromise);
  if ((post && !post.isSuccess) || !tags.isSuccess) {
    return (
      <p role="alert" className="text-destructive">
        {post && !post.isSuccess && post.error.code === "NOT_FOUND"
          ? "記事が見つかりません。削除された可能性があります。"
          : "読み込めませんでした。時間をおいて再度お試しください。"}
      </p>
    );
  }
  return (
    <PostEditor
      post={post ? post.data : null}
      tags={tags.data}
      publishTime={publishTime}
    />
  );
}
