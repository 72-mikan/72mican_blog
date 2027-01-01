import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import ListSkeleton from "../../components/ListSkeleton";
import TagIndex from "./components/TagIndex";
import TagPosts, { tagPageHref } from "./components/TagPosts";
import { parseTagPath } from "./parseTagPath";

// P-04 タグ一覧（/tags）と P-05 タグ別記事一覧（/tags/{slug}、/tags/{slug}/page/{n}）。
// 1 つのルートにまとめたのは、/tags もビルド時に生成しない（最初のアクセスで生成してキャッシュする）ため
export function generateStaticParams() {
  return [];
}

export async function generateMetadata({
  params,
}: PageProps<"/tags/[[...slug]]">): Promise<Metadata> {
  const path = parseTagPath((await params).slug);
  if (path === null) return {};
  if (path.kind === "index")
    return { title: "タグ一覧", alternates: { canonical: "/tags" } };
  return {
    title: `#${path.tagSlug} の記事${path.page > 1 ? `（${path.page} ページ目）` : ""}`,
    alternates: { canonical: tagPageHref(path.tagSlug, path.page) },
  };
}

async function TagsContent({
  paramsPromise,
}: {
  paramsPromise: PageProps<"/tags/[[...slug]]">["params"];
}) {
  const path = parseTagPath((await paramsPromise).slug);
  if (path === null) notFound();
  if (path.kind === "index") {
    return (
      <div className="flex flex-col gap-6">
        <h1 className="text-2xl font-bold">タグ一覧</h1>
        <TagIndex />
      </div>
    );
  }
  return <TagPosts tagSlug={path.tagSlug} page={path.page} />;
}

export default function TagsPage({ params }: PageProps<"/tags/[[...slug]]">) {
  return (
    <Suspense fallback={<ListSkeleton />}>
      <TagsContent paramsPromise={params} />
    </Suspense>
  );
}
