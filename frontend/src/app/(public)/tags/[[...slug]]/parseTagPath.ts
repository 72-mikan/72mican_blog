import { isValidSlug, parsePageNumber } from "@/utils/slug";

export type TagPath =
  { kind: "index" } | { kind: "tag"; tagSlug: string; page: number };

// parseTagPath は /tags 以下のパスを読む。/tags・/tags/{slug}・/tags/{slug}/page/{n}（n は 2 以上）。それ以外は null
export function parseTagPath(segments: string[] | undefined): TagPath | null {
  if (!segments || segments.length === 0) return { kind: "index" };
  const [tagSlug, keyword, rawPage, ...rest] = segments;
  if (!isValidSlug(tagSlug) || rest.length > 0) return null;
  if (keyword === undefined) return { kind: "tag", tagSlug, page: 1 };
  if (keyword !== "page" || rawPage === undefined) return null;
  const page = parsePageNumber(rawPage);
  if (page === null || page === 1) return null;
  return { kind: "tag", tagSlug, page };
}
