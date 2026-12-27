// キャッシュタグ（設計/08 §3.2）。タグ名はここだけで決める（取得側と再検証側でずれないように）。
export const CACHE_TAGS = {
  // 一覧系すべて（記事一覧・タグ別一覧・slug 一覧）
  posts: "posts",
  // タグ一覧（記事数つき）
  tags: "tags",
  // 全記事の詳細をまとめて消す用（タグ名の変更時など）
  postDetails: "post-details",
  // 個別の記事の詳細
  post: (slug: string) => `post:${slug}`,
} as const;

// 一覧系の保険の再検証間隔（秒）。毎朝の予約公開ジョブが失敗しても、遅くとも 1 時間後には表示される（設計/08 §3.3）
export const LIST_REVALIDATE_SECONDS = 3600;
