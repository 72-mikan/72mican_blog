export const SITE_NAME = "72mican blog";
export const SITE_DESCRIPTION = "72mican の個人ブログ";
export const POSTS_PER_PAGE = 10;

// サイトの URL（canonical・OGP 用）。ビルド時に埋め込まれる。未設定ならローカルの URL
export function siteUrl(): URL {
  return new URL(process.env.NEXT_PUBLIC_SITE_URL || "http://localhost:3000");
}
