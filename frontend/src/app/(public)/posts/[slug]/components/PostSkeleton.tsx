export default function PostSkeleton() {
  return (
    <div
      aria-busy="true"
      aria-label="読み込み中"
      className="flex flex-col gap-4"
    >
      <div className="h-9 w-3/4 animate-pulse rounded bg-muted" />
      <div className="h-4 w-40 animate-pulse rounded bg-muted" />
      <div className="h-64 w-full animate-pulse rounded bg-muted" />
    </div>
  );
}
