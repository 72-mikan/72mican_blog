import type { ErrorResult } from "@/types/result";

// 管理画面の操作のエラーを画面用の文言にする（設計/08 §4）
export function adminErrorMessage(
  e: ErrorResult["error"],
  subject = "記事",
): string {
  switch (e.code) {
    case "VALIDATION_ERROR":
      return "入力内容を確認してください";
    case "NOT_FOUND":
      return `${subject}が見つかりません。削除された可能性があります`;
    case "CONFLICT":
      return e.details?.some((d) => d.field === "slug")
        ? "スラッグ（または名前）がほかと重複しています"
        : "ほかの画面で更新されています。再読み込みしてからやり直してください";
    case "TOO_MANY_REQUESTS":
      return "しばらく待ってから再度お試しください";
    case "NETWORK_ERROR":
      return "サーバーに接続できませんでした。時間をおいて再度お試しください";
    default:
      return "システムエラーが発生しました。時間をおいて再度お試しください";
  }
}
