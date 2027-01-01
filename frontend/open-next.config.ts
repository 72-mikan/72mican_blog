// OpenNext（Cloudflare Workers）の設定（設計/02 §3.1「OpenNext で確認すること」）。
// - ページ・データのキャッシュ（Full Route Cache / Data Cache）は R2 に保存する
// - キャッシュタグ（updateTag / revalidateTag）の管理は D1 で行う
// - 時間での再検証（一覧の revalidate: 3600）は Durable Objects のキューで行う
import { defineCloudflareConfig } from "@opennextjs/cloudflare";
import r2IncrementalCache from "@opennextjs/cloudflare/overrides/incremental-cache/r2-incremental-cache";
import doQueue from "@opennextjs/cloudflare/overrides/queue/do-queue";
import d1NextTagCache from "@opennextjs/cloudflare/overrides/tag-cache/d1-next-tag-cache";

export default defineCloudflareConfig({
  incrementalCache: r2IncrementalCache,
  tagCache: d1NextTagCache,
  queue: doQueue,
});
