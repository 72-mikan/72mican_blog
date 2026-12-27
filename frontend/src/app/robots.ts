import type { MetadataRoute } from "next";
import { siteUrl } from "@/constants/site";

// 管理画面はクロールさせない（設計/03 §1.2）。サイトマップは Phase 2
export default function robots(): MetadataRoute.Robots {
  return {
    rules: { userAgent: "*", allow: "/", disallow: "/admin" },
    host: siteUrl().origin,
  };
}
