import type { AdminPost } from "@/types/adminPost";
import { toJstDateTimeLocal } from "@/utils/jst";
import type { PostFormValues } from "../schemas/postFormSchema";

export const EMPTY_POST_FORM: PostFormValues = {
  title: "",
  slug: "",
  excerpt: "",
  body_markdown: "",
  tag_ids: [],
  has_promotion: false,
  status: "draft",
  scheduled_date: "",
  published_at: "",
};

// toFormValues は記事をフォームの値にする（日時は JST の datetime-local）
export function toFormValues(post: AdminPost): PostFormValues {
  return {
    title: post.title,
    slug: post.slug,
    excerpt: post.excerpt,
    body_markdown: post.body_markdown ?? "",
    tag_ids: post.tags.map((t) => t.id),
    has_promotion: post.has_promotion,
    status: post.status,
    scheduled_date: post.scheduled_date ?? "",
    published_at:
      post.status === "scheduled" ? "" : toJstDateTimeLocal(post.published_at),
  };
}
