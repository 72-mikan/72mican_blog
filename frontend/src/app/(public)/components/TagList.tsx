import Link from "next/link";
import type { TagRef } from "@/types/tag";

type Props = { tags: TagRef[] };

export default function TagList({ tags }: Props) {
  if (tags.length === 0) return null;
  return (
    <ul className="flex flex-wrap gap-2" aria-label="タグ">
      {tags.map((tag) => (
        <li key={tag.slug}>
          <Link
            href={`/tags/${tag.slug}`}
            className="rounded-full bg-muted px-2.5 py-0.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground"
          >
            #{tag.name}
          </Link>
        </li>
      ))}
    </ul>
  );
}
