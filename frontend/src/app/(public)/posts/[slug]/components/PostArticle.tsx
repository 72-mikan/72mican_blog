import { notFound } from "next/navigation";
import { loadPublicPost } from "@/apis/posts.server";
import PostBody from "@/components/post/PostBody";
import { formatDate, isoDate } from "@/utils/formatDate";
import ErrorMessage from "../../../components/ErrorMessage";
import TagList from "../../../components/TagList";
import PromotionNotice from "./PromotionNotice";

type Props = { paramsPromise: Promise<{ slug: string }> };

export default async function PostArticle({ paramsPromise }: Props) {
  const { slug } = await paramsPromise;
  // 存在しない slug は Go を呼ばずに 404（loadPublicPost）
  const res = await loadPublicPost(slug);
  if (!res.isSuccess) {
    if (res.error.code === "NOT_FOUND") notFound();
    return (
      <ErrorMessage message="記事を読み込めませんでした。時間をおいて再度お試しください。" />
    );
  }
  const post = res.data;
  // 更新日は、公開日と日付が違うときだけ出す
  const updated = formatDate(post.updated_at) !== formatDate(post.published_at);

  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <h1 className="text-3xl font-bold leading-tight">{post.title}</h1>
        {post.has_promotion && <PromotionNotice />}
        <div className="flex flex-wrap gap-x-4 text-sm text-muted-foreground">
          <span>
            公開日:{" "}
            <time dateTime={isoDate(post.published_at)}>
              {formatDate(post.published_at)}
            </time>
          </span>
          {updated && (
            <span>
              更新日:{" "}
              <time dateTime={isoDate(post.updated_at)}>
                {formatDate(post.updated_at)}
              </time>
            </span>
          )}
        </div>
        <TagList tags={post.tags} />
      </header>
      {post.cover_image_url && (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={post.cover_image_url} alt="" className="w-full rounded" />
      )}
      <PostBody html={post.body_html} />
    </article>
  );
}
