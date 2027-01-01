// プロモーション（広告）を含む記事の表示（設計/03 P-03）。タイトルの直下に出す
export default function PromotionNotice() {
  return (
    <p className="rounded border bg-muted px-3 py-2 text-sm text-muted-foreground">
      本記事はプロモーション（広告）を含みます
    </p>
  );
}
