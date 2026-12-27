import { notFound } from "next/navigation";
import { fetchPublicPosts } from "@/apis/posts.server";
import ErrorMessage from "./ErrorMessage";
import Pagination from "./Pagination";
import PostCard from "./PostCard";

type Props = {
  page: number;
  tagSlug?: string;
  hrefFor: (page: number) => string;
};

// 記事一覧（トップ・ページ送り・タグ別一覧で共通）
export default async function PostList({ page, tagSlug, hrefFor }: Props) {
  const res = await fetchPublicPosts(page, tagSlug);
  if (!res.isSuccess) {
    if (res.error.code === "NOT_FOUND") notFound();
    return (
      <ErrorMessage message="記事を読み込めませんでした。時間をおいて再度お試しください。" />
    );
  }
  const { data: posts, meta } = res.data;
  // 範囲外のページ（2 ページ目以降で記事がない）は 404
  if (page > 1 && page > meta.total_pages) notFound();
  if (posts.length === 0) {
    return (
      <p className="py-12 text-center text-muted-foreground">
        まだ記事がありません。
      </p>
    );
  }
  return (
    <>
      <div>
        {posts.map((post) => (
          <PostCard key={post.id} post={post} />
        ))}
      </div>
      <Pagination
        page={meta.page}
        totalPages={meta.total_pages}
        hrefFor={hrefFor}
      />
    </>
  );
}
