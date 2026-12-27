import Link from "next/link";
import { STATUS_LABELS, type PostStatus } from "@/types/adminPost";

const FILTERS: { label: string; status?: PostStatus }[] = [
  { label: "すべて" },
  { label: STATUS_LABELS.published, status: "published" },
  { label: STATUS_LABELS.scheduled, status: "scheduled" },
  { label: STATUS_LABELS.draft, status: "draft" },
  { label: STATUS_LABELS.private, status: "private" },
];

// 絞り込みは URL の ?status= で持つ（設計/08 §5）
export default function StatusFilter({ current }: { current?: PostStatus }) {
  return (
    <nav aria-label="ステータスで絞り込む">
      <ul className="flex flex-wrap gap-1">
        {FILTERS.map((f) => {
          const active = f.status === current;
          return (
            <li key={f.label}>
              <Link
                href={f.status ? `/admin?status=${f.status}` : "/admin"}
                aria-current={active ? "page" : undefined}
                className={`rounded px-3 py-1 text-sm ${active ? "bg-primary text-primary-foreground" : "hover:bg-accent"}`}
              >
                {f.label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
