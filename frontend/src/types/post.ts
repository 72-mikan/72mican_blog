import type { TagRef } from "./tag";

export type PageMeta = {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
};

// API-P01 の 1 件
export type PublicPostSummary = {
  id: string;
  slug: string;
  title: string;
  excerpt: string;
  cover_image_url: string | null;
  published_at: string;
  has_promotion: boolean;
  tags: TagRef[];
};

export type PublicPostList = { data: PublicPostSummary[]; meta: PageMeta };

// API-P02
export type PublicPost = PublicPostSummary & {
  body_html: string;
  updated_at: string;
  author: { display_name: string };
};

// API-P05 の 1 件
export type FeedItem = {
  slug: string;
  title: string;
  published_at: string;
  updated_at: string;
};
