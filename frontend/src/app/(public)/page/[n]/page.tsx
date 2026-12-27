import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { SITE_DESCRIPTION } from "@/constants/site";
import { parsePageNumber } from "@/utils/slug";
import ListSkeleton from "../../components/ListSkeleton";
import PostList from "../../components/PostList";

// P-01 トップ（/ を /page/1 に書き換えて表示する。next.config.ts）と P-02 n ページ目。
// ビルド時には生成せず、最初のアクセスで生成してキャッシュする（ビルド時は Go を呼べないため）
export function generateStaticParams() {
  return [];
}

export async function generateMetadata({
  params,
}: PageProps<"/page/[n]">): Promise<Metadata> {
  const page = parsePageNumber((await params).n);
  if (page === null || page === 1) {
    return { description: SITE_DESCRIPTION, alternates: { canonical: "/" } };
  }
  return {
    title: `記事一覧 ${page} ページ目`,
    alternates: { canonical: `/page/${page}` },
  };
}

function hrefFor(page: number): string {
  return page === 1 ? "/" : `/page/${page}`;
}

async function PageContent({
  paramsPromise,
}: {
  paramsPromise: PageProps<"/page/[n]">["params"];
}) {
  const page = parsePageNumber((await paramsPromise).n);
  if (page === null) notFound();
  return <PostList page={page} hrefFor={hrefFor} />;
}

// page は同期のまま、params の Promise を子に渡す（設計/08 §2）
export default function PostsPage({ params }: PageProps<"/page/[n]">) {
  return (
    <Suspense fallback={<ListSkeleton />}>
      <PageContent paramsPromise={params} />
    </Suspense>
  );
}
