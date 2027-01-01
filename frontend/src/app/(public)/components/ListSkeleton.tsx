export default function ListSkeleton() {
  return (
    <div
      aria-busy="true"
      aria-label="読み込み中"
      className="flex flex-col gap-6 py-6"
    >
      {Array.from({ length: 3 }, (_, i) => (
        <div key={i} className="flex flex-col gap-2">
          <div className="h-4 w-24 animate-pulse rounded bg-muted" />
          <div className="h-6 w-3/4 animate-pulse rounded bg-muted" />
          <div className="h-4 w-full animate-pulse rounded bg-muted" />
        </div>
      ))}
    </div>
  );
}
