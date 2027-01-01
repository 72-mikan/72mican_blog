import type { Metadata } from "next";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import LoginForm from "./components/LoginForm";

// A-01 ログイン。静的な画面（セッションの確認はしない）。管理画面なので検索エンジンに載せない
export const metadata: Metadata = {
  title: "ログイン",
  robots: { index: false, follow: false },
};

export default function LoginPage() {
  // サイトキーは公開してよい値（ビルド時に埋め込まれる）
  const siteKey = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY ?? "";
  return (
    <main className="flex flex-1 items-center justify-center px-4 py-16">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle>
            <h1 className="text-xl font-bold">管理画面にログイン</h1>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <LoginForm turnstileSiteKey={siteKey} />
        </CardContent>
      </Card>
    </main>
  );
}
