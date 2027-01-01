import type { Metadata } from "next";
import { Suspense } from "react";
import PostEditorLoader from "../../components/PostEditorLoader";
import { loadPost, loadTags, publishTime } from "../../loadEditorData";
import EditHeader from "./EditHeader";

export const metadata: Metadata = { title: "記事の編集" };

// A-04 記事の編集
export default function EditPostPage({
  params,
}: PageProps<"/admin/posts/[id]/edit">) {
  const postPromise = params.then(({ id }) => loadPost(id));
  const tagsPromise = loadTags();
  return (
    <div className="flex flex-col gap-6">
      <Suspense fallback={<h1 className="text-2xl font-bold">記事の編集</h1>}>
        <EditHeader postPromise={postPromise} />
      </Suspense>
      <Suspense
        fallback={<div className="h-96 animate-pulse rounded bg-muted" />}
      >
        <PostEditorLoader
          postPromise={postPromise}
          tagsPromise={tagsPromise}
          publishTime={publishTime()}
        />
      </Suspense>
    </div>
  );
}
