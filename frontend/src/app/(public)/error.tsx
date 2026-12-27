"use client";

// 公開画面の想定外のエラー（設計/08 §4）。エラーの内容は画面に出さない
export default function PublicError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <div
      role="alert"
      className="flex flex-col items-center gap-4 py-16 text-center"
    >
      <h1 className="text-2xl font-bold">エラーが発生しました</h1>
      <p className="text-muted-foreground">時間をおいて再度お試しください。</p>
      <button
        type="button"
        onClick={reset}
        className="rounded border px-4 py-2 hover:bg-accent"
      >
        再読み込み
      </button>
    </div>
  );
}
