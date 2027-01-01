export default function AdminLoading() {
  return (
    <div
      aria-busy="true"
      aria-label="読み込み中"
      className="flex flex-col gap-3"
    >
      <div className="h-8 w-48 animate-pulse rounded bg-muted" />
      <div className="h-40 w-full animate-pulse rounded bg-muted" />
    </div>
  );
}
