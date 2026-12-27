import Link from "next/link";
import type { AdminPost } from "@/types/adminPost";
import type { Result } from "@/types/result";
import { formatDateTime } from "@/utils/formatDate";
import StatusBadge from "../../../components/StatusBadge";

// 編集画面の見出しと今の状態（例: 「予約中: 2027/01/01 07:00 に公開」）
export default async function EditHeader({
  postPromise,
}: {
  postPromise: Promise<Result<AdminPost>>;
}) {
  const res = await postPromise;
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-3">
        <Link
          href="/admin"
          className="text-sm text-muted-foreground hover:underline"
        >
          ← 記事一覧
        </Link>
      </div>
      <h1 className="text-2xl font-bold">記事の編集</h1>
      {res.isSuccess && (
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <StatusBadge status={res.data.status} />
          {res.data.status === "scheduled" && res.data.published_at && (
            <span>{formatDateTime(res.data.published_at)} に公開</span>
          )}
          {res.data.is_visible && (
            <a
              href={`/posts/${res.data.slug}`}
              target="_blank"
              rel="noopener"
              className="underline"
            >
              公開ページを見る
            </a>
          )}
        </div>
      )}
    </div>
  );
}
