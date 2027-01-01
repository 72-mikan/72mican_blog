import { expect, test as setup } from "@playwright/test";
import { totp } from "./totp";

const STATE = "playwright/.auth/admin.json";

// devseed（compose の e2e-seed）が作ったローカル用の管理者でログインする
setup("管理者でログインする", async ({ page }) => {
  const email = process.env.SEED_ADMIN_EMAIL || "admin@example.com";
  const password = process.env.SEED_ADMIN_PASSWORD;
  const secret = process.env.SEED_ADMIN_TOTP_SECRET;
  if (!password || !secret) {
    throw new Error(
      "backend/.env に SEED_ADMIN_PASSWORD と SEED_ADMIN_TOTP_SECRET を設定してください",
    );
  }

  await page.goto("/admin/login");
  await page.getByLabel("メールアドレス").fill(email);
  await page.getByLabel("パスワード").fill(password);
  await page.getByLabel("認証コード").fill(totp(secret));
  // Turnstile はテスト用のサイトキー（常に成功）。成功するとボタンが押せるようになる
  const submit = page.getByRole("button", { name: "ログイン" });
  await expect(submit).toBeEnabled({ timeout: 90_000 });
  await submit.click();

  await page.waitForURL("**/admin");
  await expect(page.getByRole("heading", { name: "記事" })).toBeVisible();
  await page.context().storageState({ path: STATE });
});
