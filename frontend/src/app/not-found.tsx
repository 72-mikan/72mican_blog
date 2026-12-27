import type { Metadata } from "next";
import Link from "next/link";

// P-98 404（存在しない記事・非公開の記事も同じ表示）
export const metadata: Metadata = { title: "ページが見つかりません" };

export default function NotFound() {
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col items-center gap-4 px-4 py-24 text-center">
      <h1 className="text-2xl font-bold">ページが見つかりません</h1>
      <p className="text-muted-foreground">
        URL が間違っているか、ページが削除された可能性があります。
      </p>
      <Link href="/" className="underline">
        トップページへ
      </Link>
    </main>
  );
}
