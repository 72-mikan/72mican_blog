import { STATUS_LABELS, type PostStatus } from "@/types/adminPost";

const COLORS: Record<PostStatus, string> = {
  published:
    "bg-green-100 text-green-800 dark:bg-green-900/40 dark:text-green-200",
  scheduled: "bg-blue-100 text-blue-800 dark:bg-blue-900/40 dark:text-blue-200",
  draft: "bg-muted text-muted-foreground",
  private:
    "bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200",
};

export default function StatusBadge({ status }: { status: PostStatus }) {
  return (
    <span
      className={`inline-block rounded px-2 py-0.5 text-xs font-medium whitespace-nowrap ${COLORS[status]}`}
    >
      {STATUS_LABELS[status]}
    </span>
  );
}
