// E2E テスト（設計/08 §8・設計/09 §6）。コンテナで動かす: docker compose --profile e2e run --rm e2e
import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  // 記事の作成 → 公開 → 削除は順番に行う。開発サーバーの初回のコンパイルを待てるよう長めにする
  fullyParallel: false,
  workers: 1,
  timeout: 120_000,
  expect: { timeout: 30_000 },
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:3000",
    locale: "ja-JP",
    timezoneId: "Asia/Tokyo",
    trace: "retain-on-failure",
    navigationTimeout: 90_000,
  },
  projects: [
    // ログインは 1 回だけ行い、その状態をほかのテストで使い回す（設計/09 §7）
    { name: "setup", testMatch: /auth\.setup\.ts/ },
    {
      name: "chromium",
      use: {
        ...devices["Desktop Chrome"],
        storageState: "playwright/.auth/admin.json",
      },
      dependencies: ["setup"],
    },
  ],
});
