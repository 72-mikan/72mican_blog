import Link from "next/link";
import { fetchPublicTags } from "@/apis/tags.server";
import ErrorMessage from "../../../components/ErrorMessage";

// P-04 タグ一覧（公開中の記事があるタグと記事数）
export default async function TagIndex() {
  const res = await fetchPublicTags();
  if (!res.isSuccess) {
    return (
      <ErrorMessage message="タグを読み込めませんでした。時間をおいて再度お試しください。" />
    );
  }
  if (res.data.length === 0) {
    return (
      <p className="py-12 text-center text-muted-foreground">
        まだタグがありません。
      </p>
    );
  }
  return (
    <ul className="flex flex-wrap gap-3">
      {res.data.map((tag) => (
        <li key={tag.slug}>
          <Link
            href={`/tags/${tag.slug}`}
            className="inline-flex items-center gap-2 rounded-full border px-3 py-1 hover:bg-accent"
          >
            #{tag.name}
            <span className="text-sm text-muted-foreground">
              {tag.post_count}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
