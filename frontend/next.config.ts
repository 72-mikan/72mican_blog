import type { NextConfig } from "next";

// Cache Components（`use cache`）は使わない（設計/08）。キャッシュは fetch のタグと updateTag / revalidateTag で管理する
const nextConfig: NextConfig = {
  // トップ（/）は 1 ページ目の一覧（/page/[n]）で表示する。/page/[n] はビルド時に生成せず、最初のアクセスで生成して
  // キャッシュする（ビルド時は Go を呼べないため。秘密の値は実行時にだけ渡す）
  async rewrites() {
    return {
      beforeFiles: [{ source: "/", destination: "/page/1" }],
      afterFiles: [],
      fallback: [],
    };
  },
  // 1 ページ目の URL は / にそろえる
  async redirects() {
    return [{ source: "/page/1", destination: "/", permanent: true }];
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
