import { expect, test } from "@playwright/test";

test("ログイン中は公開画面のヘッダーから管理画面へ移れる", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "管理画面" }).click();
  await expect(page).toHaveURL(/\/admin$/);
});

test.describe("ログインしていない閲覧者", () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test("管理画面へのリンクは出ない", async ({ page }) => {
    // JS の読み込みが終わってから確かめる（出るとしたら読み込みの後なので）
    await page.goto("/", { waitUntil: "networkidle" });
    await expect(page.getByRole("link", { name: "About" })).toBeVisible();
    await expect(page.getByRole("link", { name: "管理画面" })).toHaveCount(0);
  });
});
