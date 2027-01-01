// 記事・タグの slug の形式（Go と同じ。設計/05）
export const SLUG_PATTERN = /^[a-z0-9]+(-[a-z0-9]+)*$/;

export function isValidSlug(slug: string): boolean {
  return slug.length <= 200 && SLUG_PATTERN.test(slug);
}

// parsePageNumber は URL のページ番号を数にする。1 以上の整数でなければ null
export function parsePageNumber(raw: string): number | null {
  if (!/^[1-9][0-9]{0,4}$/.test(raw)) return null;
  return Number(raw);
}
