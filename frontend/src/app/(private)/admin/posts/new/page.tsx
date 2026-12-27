import type { Metadata } from "next";
import { Suspense } from "react";
import PostEditorLoader from "../components/PostEditorLoader";
import { loadTags, publishTime } from "../loadEditorData";

export const metadata: Metadata = { title: "記事の作成" };

// A-03 記事の新規作成。データの取得は await せずに Promise をフォームへ渡す
export default function NewPostPage() {
  const tagsPromise = loadTags();
  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-2xl font-bold">記事の作成</h1>
      <Suspense
        fallback={<div className="h-96 animate-pulse rounded bg-muted" />}
      >
        <PostEditorLoader
          postPromise={null}
          tagsPromise={tagsPromise}
          publishTime={publishTime()}
        />
      </Suspense>
    </div>
  );
}
