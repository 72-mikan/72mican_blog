import type { PostStatus } from "@/types/adminPost";

// 状態遷移図（設計/01 §3.3）で、今のステータスから選べるもの（今のステータス自身を含む）
const MOVES: Record<PostStatus, PostStatus[]> = {
  draft: ["draft", "published", "scheduled"],
  scheduled: ["scheduled", "published", "draft"],
  published: ["published", "private", "draft"],
  private: ["private", "published", "scheduled", "draft"],
};

// statusOptions は公開設定で選べるステータス。新規作成では非公開を選べない
export function statusOptions(current: PostStatus | null): PostStatus[] {
  return current === null
    ? ["draft", "published", "scheduled"]
    : MOVES[current];
}

const OPTION_LABELS: Record<PostStatus, string> = {
  draft: "下書き",
  published: "今すぐ公開",
  scheduled: "予約",
  private: "非公開",
};

export function optionLabel(
  status: PostStatus,
  current: PostStatus | null,
): string {
  if (status === "published" && current === "published") return "公開";
  if (status === "published" && current === "private") return "再公開";
  return OPTION_LABELS[status];
}

// submitLabel は保存ボタンの文言（設計/03 A-03）
export function submitLabel(
  status: PostStatus,
  current: PostStatus | null,
): string {
  if (current !== null && status === current) return "更新する";
  switch (status) {
    case "draft":
      return "下書き保存";
    case "published":
      return "公開する";
    case "scheduled":
      return "予約する";
    case "private":
      return "非公開で保存";
  }
}
