import { notFound } from "next/navigation";
import { fetchPublicTags } from "@/apis/tags.server";
import ErrorMessage from "../../../components/ErrorMessage";
import PostList from "../../../components/PostList";

type Props = { tagSlug: string; page: number };

export function tagPageHref(tagSlug: string, page: number): string {
  return page === 1 ? `/tags/${tagSlug}` : `/tags/${tagSlug}/page/${page}`;
}

// P-05 タグ別記事一覧。タグ一覧（キャッシュ済み）にないタグは Go の記事一覧を呼ばずに 404（設計/08 §3.4）
export default async function TagPosts({ tagSlug, page }: Props) {
  const tags = await fetchPublicTags();
  if (!tags.isSuccess) {
    return (
      <ErrorMessage message="記事を読み込めませんでした。時間をおいて再度お試しください。" />
    );
  }
  const tag = tags.data.find((t) => t.slug === tagSlug);
  if (!tag) notFound();
  return (
    <div className="flex flex-col gap-2">
      <h1 className="text-2xl font-bold">#{tag.name} の記事</h1>
      <PostList
        page={page}
        tagSlug={tag.slug}
        hrefFor={(p) => tagPageHref(tag.slug, p)}
      />
    </div>
  );
}
