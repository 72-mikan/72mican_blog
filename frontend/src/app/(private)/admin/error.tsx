"use client";

// 管理画面の想定外のエラー。エラーの内容は画面に出さない
export default function AdminError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <div role="alert" className="flex flex-col gap-4 py-8">
      <h1 className="text-xl font-bold">エラーが発生しました</h1>
      <p className="text-muted-foreground">時間をおいて再度お試しください。</p>
      <div>
        <button
          type="button"
          onClick={reset}
          className="rounded border px-4 py-2 hover:bg-accent"
        >
          再読み込み
        </button>
      </div>
    </div>
  );
}
