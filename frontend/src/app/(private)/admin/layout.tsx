import type { Metadata } from "next";
import { requireAdmin } from "@/lib/auth";
import AdminNav from "./components/AdminNav";

// 管理画面の共通レイアウト（サイドメニュー + セッションの確認）。cookies() を使うので動的レンダリングになる
export const metadata: Metadata = {
  title: { default: "管理画面", template: "%s | 管理画面" },
  robots: { index: false, follow: false },
};

export default async function AdminLayout({ children }: LayoutProps<"/admin">) {
  const { me } = await requireAdmin();
  return (
    <div className="flex min-h-full flex-1 flex-col md:flex-row">
      <AdminNav displayName={me.display_name} />
      <main className="flex-1 px-4 py-6 md:px-8">{children}</main>
    </div>
  );
}
