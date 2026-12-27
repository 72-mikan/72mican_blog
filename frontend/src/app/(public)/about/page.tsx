import type { Metadata } from "next";
import { SITE_NAME } from "@/constants/site";

// P-06 プロフィール（SSG。データの取得なし）
export const metadata: Metadata = {
  title: "About",
  alternates: { canonical: "/about" },
};

export default function AboutPage() {
  return (
    <article className="flex flex-col gap-4">
      <h1 className="text-2xl font-bold">About</h1>
      <p>
        {SITE_NAME} は、72mican
        が日々の開発で学んだことを書き残す個人ブログです。
      </p>
      <p className="text-muted-foreground">
        プロフィールの詳しい内容は準備中です。
      </p>
    </article>
  );
}
