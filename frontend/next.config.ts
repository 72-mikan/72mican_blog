import type { NextConfig } from "next";

// Cache Components（`use cache`）は使わない（設計/08）。キャッシュは fetch のタグと updateTag / revalidateTag で管理する
const nextConfig: NextConfig = {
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
