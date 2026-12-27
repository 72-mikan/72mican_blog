import type { Metadata } from "next";
import { Suspense } from "react";
import { loadPublicPost } from "@/apis/posts.server";
import PostArticle from "./components/PostArticle";
import PostSkeleton from "./components/PostSkeleton";

// P-03 記事詳細。ビルド時には生成せず、最初のアクセスで生成してキャッシュする
export function generateStaticParams() {
  return [];
}

// 記事データは PostArticle と同じ fetch なので、Request Memoization と Data Cache で Go へのリクエストは 1 回で済む
export async function generateMetadata({
  params,
}: PageProps<"/posts/[slug]">): Promise<Metadata> {
  const { slug } = await params;
  const res = await loadPublicPost(slug);
  if (!res.isSuccess) return {};
  const post = res.data;
  return {
    title: post.title,
    description: post.excerpt,
    alternates: { canonical: `/posts/${post.slug}` },
    openGraph: {
      type: "article",
      title: post.title,
      description: post.excerpt,
      url: `/posts/${post.slug}`,
      publishedTime: post.published_at,
      modifiedTime: post.updated_at,
      tags: post.tags.map((t) => t.name),
      images: post.cover_image_url ? [post.cover_image_url] : undefined,
    },
  };
}

export default function PostPage({ params }: PageProps<"/posts/[slug]">) {
  return (
    <Suspense fallback={<PostSkeleton />}>
      <PostArticle paramsPromise={params} />
    </Suspense>
  );
}
