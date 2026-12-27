import type { NextConfig } from "next";
import { originOf, publicCsp } from "./src/lib/csp";

const isDev = process.env.NODE_ENV === "development";

// すべての画面に付けるヘッダー（非公開「セキュリティ設計」§8）
const securityHeaders = [
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  {
    key: "Permissions-Policy",
    value: "camera=(), microphone=(), geolocation=(), payment=()",
  },
  // HTTPS でだけ意味を持つ（ローカルの http では無視される）
  {
    key: "Strict-Transport-Security",
    value: "max-age=63072000; includeSubDomains",
  },
];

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
  async headers() {
    return [
      { source: "/:path*", headers: securityHeaders },
      // 公開画面の CSP（nonce なし。静的に配信するため）。管理画面（/admin）は proxy.ts で付ける
      {
        source: "/((?!admin$|admin/).*)",
        headers: [
          {
            key: "Content-Security-Policy",
            value: publicCsp({
              isDev,
              mediaOrigin: originOf(process.env.NEXT_PUBLIC_MEDIA_BASE_URL),
            }),
          },
        ],
      },
    ];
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
