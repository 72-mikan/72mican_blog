"use client";

// 最後の砦（ルートレイアウトでのエラー）。html と body を自分で出す
export default function GlobalError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <html lang="ja">
      <body
        style={{
          fontFamily: "system-ui, sans-serif",
          textAlign: "center",
          padding: "4rem 1rem",
        }}
      >
        <h1>エラーが発生しました</h1>
        <p>時間をおいて再度お試しください。</p>
        <button type="button" onClick={reset}>
          再読み込み
        </button>
      </body>
    </html>
  );
}
