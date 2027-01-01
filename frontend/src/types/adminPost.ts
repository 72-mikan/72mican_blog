import type { PageMeta } from "./post";

export const POST_STATUSES = [
  "draft",
  "scheduled",
  "published",
  "private",
] as const;
export type PostStatus = (typeof POST_STATUSES)[number];

export type AdminTag = { id: string; name: string; slug: string };

export type AdminTagWithCount = AdminTag & {
  post_count: number;
  created_at: string;
  updated_at: string;
};

// API-M01 / M02 の記事（一覧では body_markdown・body_html を含まない）
export type AdminPost = {
  id: string;
  slug: string;
  title: string;
  excerpt: string;
  body_markdown?: string;
  body_html?: string;
  cover_media_id: string | null;
  cover_image_url: string | null;
  status: PostStatus;
  published_at: string | null;
  scheduled_date: string | null;
  has_promotion: boolean;
  tags: AdminTag[];
  is_visible: boolean;
  created_at: string;
  // 楽観ロックに使う（編集を始めたときの値を更新時に送る）
  updated_at: string;
};

export type AdminPostList = { data: AdminPost[]; meta: PageMeta };

// API-M03 / M04 に送る値
export type PostPayload = {
  title: string;
  slug: string;
  excerpt: string;
  body_markdown: string;
  cover_media_id: string | null;
  status: PostStatus;
  published_at: string | null;
  scheduled_date: string | null;
  has_promotion: boolean;
  tag_ids: string[];
};

export type UpdatePostResult = {
  post: AdminPost;
  previous_slug: string;
  was_visible: boolean;
  is_visible: boolean;
};

export type StatusChangeResult = {
  id: string;
  slug: string;
  status: PostStatus;
  published_at: string | null;
  scheduled_date: string | null;
  is_visible: boolean;
  was_visible: boolean;
  updated_at: string;
};

export type DeletePostResult = {
  id: string;
  slug: string;
  was_visible: boolean;
};

export const STATUS_LABELS: Record<PostStatus, string> = {
  draft: "下書き",
  scheduled: "予約中",
  published: "公開",
  private: "非公開",
};
