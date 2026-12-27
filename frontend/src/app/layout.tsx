import type { Metadata } from "next";
import "./globals.css";

// ルートレイアウトでは cookies() などの動的 API を使わない（公開ページを静的に配信するため。設計/08 §1）
export const metadata: Metadata = {
  title: {
    default: "72mican blog",
    template: "%s | 72mican blog",
  },
  description: "72mican の個人ブログ",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="ja" className="h-full antialiased">
      <body className="flex min-h-full flex-col">{children}</body>
    </html>
  );
}
