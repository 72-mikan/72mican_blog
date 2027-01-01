export type TagRef = { name: string; slug: string };

export type PublicTag = TagRef & { post_count: number };
