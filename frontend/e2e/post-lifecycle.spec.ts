import { expect, test } from "@playwright/test";

// 開発サーバー（next dev）は notFound() でもステータスを 200 で返すことがあるので、表示で確かめる
// （本番のビルドで 404 になることは next start・workerd で確認済み）
const NOT_FOUND = "ページが見つかりません";

// ログイン → 記事作成 → 公開 → 公開側に表示 → 削除（設計/08 §8）
test("記事を作成して公開し、公開ページに表示されたあと削除する", async ({
  page,
  browser,
}) => {
  const stamp = Date.now().toString(36);
  const title = `E2E の記事 ${stamp}`;
  const slug = `e2e-${stamp}`;

  // 1. 下書きで作成する
  await page.goto("/admin/posts/new");
  await page.getByLabel("タイトル").fill(title);
  await page.getByLabel("スラッグ（URL）").fill(slug);
  await page
    .getByLabel("本文（Markdown）")
    .fill("## 見出し\n\nE2E で作った**本文**です。");
  await page.getByRole("button", { name: "下書き保存" }).click();
  await page.waitForURL(/\/admin\/posts\/[0-9a-f-]+\/edit$/);
  await expect(page.getByLabel("タイトル")).toHaveValue(title);

  // 下書きは公開側に出ない（ログインしていない別のブラウザで見る）
  const visitor = await browser.newContext({
    storageState: { cookies: [], origins: [] },
  });
  const pub = await visitor.newPage();
  await pub.goto(`/posts/${slug}`);
  await expect(pub.getByText(NOT_FOUND)).toBeVisible();

  // 2. 公開する
  await page.getByRole("radio", { name: "今すぐ公開" }).check();
  await page.getByRole("button", { name: "公開する" }).click();
  await expect(page.getByText("保存しました")).toBeVisible();

  // 3. 公開側に表示される（一覧・記事ページ）
  await pub.goto("/");
  await expect(pub.getByRole("link", { name: title })).toBeVisible();
  await pub.getByRole("link", { name: title }).click();
  await expect(pub).toHaveURL(new RegExp(`/posts/${slug}$`));
  await expect(
    pub.getByRole("heading", { level: 1, name: title }),
  ).toBeVisible();
  await expect(pub.getByRole("heading", { name: "見出し" })).toBeVisible();

  // 4. 削除する（確認ダイアログ）
  await page.getByRole("button", { name: "削除" }).click();
  await page.getByRole("button", { name: "削除する" }).click();
  await page.waitForURL(/\/admin$/);
  await expect(page.getByText(title)).toHaveCount(0);

  // 公開側からも消える
  await pub.goto(`/posts/${slug}`);
  await expect(pub.getByText(NOT_FOUND)).toBeVisible();
  await pub.goto("/");
  await expect(pub.getByRole("link", { name: title })).toHaveCount(0);
  await visitor.close();
});
