import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { buttonVariants } from "@/components/ui/button";
import { POST_STATUSES, type PostStatus } from "@/types/adminPost";
import { parsePageNumber } from "@/utils/slug";
import PostTable from "./components/PostTable";
import StatusFilter from "./components/StatusFilter";

export const metadata: Metadata = { title: "記事" };

function parseQuery(sp: Record<string, string | string[] | undefined>): {
  status?: PostStatus;
  page: number;
} {
  const rawStatus = typeof sp.status === "string" ? sp.status : undefined;
  const status = POST_STATUSES.find((s) => s === rawStatus);
  const page = (typeof sp.page === "string" && parsePageNumber(sp.page)) || 1;
  return { status, page };
}

async function Content({
  searchParams,
}: {
  searchParams: PageProps<"/admin">["searchParams"];
}) {
  const query = parseQuery(await searchParams);
  return (
    <div className="flex flex-col gap-4">
      <StatusFilter current={query.status} />
      <PostTable status={query.status} page={query.page} />
    </div>
  );
}

// A-02 ダッシュボード（記事の管理一覧）。絞り込みとページは URL のクエリで持つ
export default function AdminHome({ searchParams }: PageProps<"/admin">) {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-bold">記事</h1>
        <Link href="/admin/posts/new" className={buttonVariants()}>
          新規作成
        </Link>
      </div>
      <Suspense
        fallback={<div className="h-40 animate-pulse rounded bg-muted" />}
      >
        <Content searchParams={searchParams} />
      </Suspense>
    </div>
  );
}
