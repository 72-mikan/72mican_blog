import Link from "next/link";
import { SITE_NAME } from "@/constants/site";
import AdminLink from "./components/AdminLink";

// 公開画面の共通レイアウト。動的 API（cookies / headers）を使わない（静的に配信するため。設計/08 §3.1）
export default function PublicLayout({ children }: LayoutProps<"/">) {
  return (
    <>
      <header className="border-b">
        <div className="mx-auto flex max-w-3xl flex-wrap items-center justify-between gap-2 px-4 py-4">
          <Link href="/" className="text-xl font-bold">
            {SITE_NAME}
          </Link>
          <nav aria-label="メインメニュー">
            <ul className="flex gap-4 text-sm">
              <li>
                <Link href="/" className="hover:underline">
                  ホーム
                </Link>
              </li>
              <li>
                <Link href="/tags" className="hover:underline">
                  タグ
                </Link>
              </li>
              <li>
                <Link href="/about" className="hover:underline">
                  About
                </Link>
              </li>
              <AdminLink />
            </ul>
          </nav>
        </div>
      </header>
      <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-8">
        {children}
      </main>
      <footer className="border-t">
        <div className="mx-auto max-w-3xl px-4 py-6 text-center text-sm text-muted-foreground">
          © {SITE_NAME}
        </div>
      </footer>
    </>
  );
}
