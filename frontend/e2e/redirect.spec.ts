import { expect, test } from "@playwright/test";

// ログインしていない状態（Cookie なし）
test.use({ storageState: { cookies: [], origins: [] } });

test("未ログインで /admin を開くとログイン画面へ移る", async ({ page }) => {
  await page.goto("/admin");
  await expect(page).toHaveURL(/\/admin\/login$/);
  await expect(
    page.getByRole("heading", { name: "管理画面にログイン" }),
  ).toBeVisible();
});

test("未ログインで記事の作成画面を開いてもログイン画面へ移る", async ({
  page,
}) => {
  await page.goto("/admin/posts/new");
  await expect(page).toHaveURL(/\/admin\/login$/);
});
