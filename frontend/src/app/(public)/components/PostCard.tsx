import Link from "next/link";
import type { PublicPostSummary } from "@/types/post";
import { formatDate, isoDate } from "@/utils/formatDate";
import TagList from "./TagList";

type Props = { post: PublicPostSummary };

export default function PostCard({ post }: Props) {
  return (
    <article className="flex gap-4 border-b py-6 last:border-b-0">
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <time dateTime={isoDate(post.published_at)}>
            {formatDate(post.published_at)}
          </time>
          {post.has_promotion && (
            <span
              className="rounded border px-1.5 text-xs"
              title="この記事はプロモーションを含みます"
            >
              PR
            </span>
          )}
        </div>
        <h2 className="text-xl font-bold">
          <Link href={`/posts/${post.slug}`} className="hover:underline">
            {post.title}
          </Link>
        </h2>
        {post.excerpt && (
          <p className="line-clamp-3 text-muted-foreground">{post.excerpt}</p>
        )}
        <TagList tags={post.tags} />
      </div>
      {post.cover_image_url && (
        // 画像はアップロード時に WebP に変換済みなので、最適化（next/image）は使わない（Workers で動かすため）
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={post.cover_image_url}
          alt=""
          width={160}
          height={90}
          loading="lazy"
          className="hidden h-[90px] w-40 shrink-0 rounded object-cover sm:block"
        />
      )}
    </article>
  );
}
