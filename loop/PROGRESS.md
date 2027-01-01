# 進捗の記録

## 要確認（人の判断が必要なこと）

<!-- ループが追記する。人が答えたら、答えを書いて「解決済み」に移す -->

- **PostgreSQL のバージョン**（T01）: Neon のプロジェクトがまだないので、ローカルは最新のメジャー（`postgres:18`）にした。Neon を作るときに同じメジャーを選ぶか、違う場合は `docker-compose.yml` の `db` を合わせる。
- **ループの起動に「信頼済み」の登録が必要**（2026-12-27）: `scripts/loop.sh` で起動した `claude -p` が「このフォルダは信頼されていない」として `.claude/settings.json` の許可リストを無視したため、コマンドを実行できなかった。一度このフォルダで Claude Code を対話モードで起動し、信頼の確認に同意してから `scripts/loop.sh` を使う。

- **argon2id のパラメータ**（T06）: 非公開の設計書の値はリポジトリに書かず、環境変数（`ARGON2_MEMORY_KIB`・`ARGON2_TIME`・`ARGON2_THREADS`）で渡す形にした。既定値は OWASP の推奨の最小値。本番で `createadmin` を実行するときに、非公開の設計書の値を環境変数で渡すこと。
- **パスワードの最小の長さ**（T06）: `createadmin` は 12 文字未満を拒否する（非公開の設計書の推奨値はリポジトリに書いていない）。推奨値で強制したい場合は判断がほしい。

- **ログイン試行の制限の値**（T07）: `LOGIN_FAIL_WINDOW`・`LOGIN_MAX_FAILS_PER_EMAIL`・`LOGIN_MAX_FAILS_PER_IP` は必須の環境変数にし、既定値をコードに書いていない。`.env.example` とローカルの `.env` にはダミー値（10m / 3 / 10）を入れた。本番の値は非公開の設計書に従って Secret Manager に設定する。

- **Node.js のバージョン**（T10）: `frontend/.node-version` は 26.15.1（作業時点の Active LTS）にした。設計書には具体的なバージョンがない。24（Maintenance LTS）にしたい場合は `.node-version` と `frontend/Dockerfile` の `NODE_VERSION` を変える。

- **公開画面をビルド時に生成しない作り**（T12）: 本番の秘密の値（`API_HMAC_SECRET`）は Workers の実行時にだけ渡すので、ビルド時には Go を呼べない。そのため公開画面はすべて「ビルド時は生成せず、最初のアクセスで生成してキャッシュする」形（`generateStaticParams` が空配列）にした。`/` は `/page/1` に書き換え（`next.config.ts` の rewrites）、`/tags` は `/tags/[[...slug]]`（タグ一覧とタグ別一覧を 1 つのルートにまとめた）。タグ別一覧の 2 ページ目以降は `/tags/{slug}/page/{n}`。設計書（03・07 §1 のディレクトリ）の形と違うので、問題がなければ設計書に反映してほしい。
- **目次・前後の記事**（T12）: 設計/03 P-03 で「任意」の目次と前後の記事リンクは作っていない。
- **ローカル用のコマンド devseed**（T12）: E2E と画面の確認のため、決まった管理者（パスワードと TOTP の秘密の値は `backend/.env` の `SEED_*`）とサンプルの記事を作る `cmd/devseed` を足した（設計/09 §7 の「テスト用 DB の管理者の秘密の値からコードを計算する」のため）。ローカルの DB（ホストが db / localhost）以外と `APP_ENV=production` では動かない。設計/09 に手順を追記してほしい。

- **ログイン画面の CSP**（T13）: ログイン画面は設計どおり静的な画面にしたので nonce を使えない。ログイン画面だけ nonce なしの CSP（`script-src 'self' 'unsafe-inline'` + Turnstile）にし、ログイン後の管理画面は nonce つき。また管理画面の CSP に `style-src 'self' 'unsafe-inline'` を足した（UI 部品の style 属性は nonce で許可できないため）。

- **管理画面で作っていないもの**（T14）: アイキャッチ画像の選択（画像管理が Phase 2 のため。`cover_media_id` は常に null で送る）、記事の編集画面からのタグの新規作成（タグ管理の画面で作る。リンクを出している）、プレビュー（Phase 2）。

- **OpenNext のキャッシュの保存先**（T15）: ページ・データは R2、キャッシュタグは D1、時間での再検証は Durable Objects のキュー（OpenNext の標準の組み合わせ）にした（`frontend/open-next.config.ts`・`wrangler.jsonc`）。デプロイの準備（T18）で R2 のバケット `blog-72mican-opennext-cache` と D1 のデータベース `blog-72mican-tag-cache` を作り、`wrangler.jsonc` の `database_id` を置き換える必要がある。Worker の名前は仮に `blog-72mican` にした。

## 解決済み

- （なし）

## 記録

<!-- 新しい記録を一番上に追記する。書式:
### YYYY-MM-DD HH:MM T00 タスク名（[x] 完了 / [~] 途中 / [!] ブロック）
- やったこと:
- 判断したこと:
- 次回への申し送り:
-->

### 2026-12-28 00:36 T17 リリース前チェックリストのうちローカルで確かめられるもの（[x] 完了）
非公開「セキュリティ設計」§11 の項目を番号（上から 1〜20）で記録する。

| 番号 | 結果 | 確かめ方 |
|--|--|--|
| 1 | ローカルで確認済み（本番でも確認する） | `.next/static`・`.open-next/assets`（ブラウザに配るファイル）に Go の URL・環境変数名・HMAC と CRON の秘密の値が含まれないこと。本番の DevTools での確認は T18 で行う |
| 2 | 確認済み | `curl localhost:8080/api/v1/posts` → 401。Go の `TestVerifyHMAC_Rejects`・`TestPublic_RequiresSignature` |
| 3 | 確認済み | 0 秒前の署名 → 200、301 秒前・400 秒前 → 401（ローカルの Go に送って確認）。`TestVerifyHMAC_Rejects` |
| 4 | 確認済み | `apicall` でログイン → ログアウト → 古いトークンで `me`・記事一覧 → 401。`TestAuth_LoginMeLogout` |
| 5 | 確認済み | `TestPublic_OnlyVisiblePosts`（下書き・非公開・公開日時前の予約）。`next start`・workerd で下書きの記事ページが 404（T12・T15）、E2E |
| 6 | 一部確認済み | 公開 URL と一覧から消えること（キャッシュの更新を含む）を E2E で `next dev`・`next start`・workerd（`web-preview`）の 3 つで確認。RSS・サイトマップは Phase 2 で作るので未確認 |
| 7 | 未確認（Phase 2） | 定期ジョブの Route Handler は Phase 2（予約公開）で作る |
| 8 | 一部確認済み | ローカルの `blog_api` ロールでテーブルの作成・削除が拒否される。Neon の Data API は本番の設定なので T18 で確認する |
| 9 | 未確認（本番・Phase 2） | 画像のアップロードは Phase 2。R2 のバケットの設定は本番 |
| 10 | 確認済み | `TestRender_Sanitize`、E2E で本文に書いた script・`javascript:` のリンクが実行・出力されないこと |
| 11 | 確認済み（本番の値は T18 で確認） | `TestAuth_TooManyAttemptsByEmail`・`ByIP`・`WithWrongCodeOnly`（今回追加。認証コードだけを間違えた場合）。回数と期間は環境変数なので、本番の値が設計どおりかは T18 で確認する |
| 12 | 確認済み | `TestAuth_InvalidCredentialsAreIndistinguishable` |
| 13 | 確認済み | `TestAuth_TOTPCodeCannotBeReused` |
| 14 | 確認済み | ローカルの DB の `totp_secret` が元の値と一致しない（暗号化して保存）。`TestSecretBox` |
| 15 | 確認済み | `TestResetTOTP`（秘密の値が置き換わり、セッションが全部消える） |
| 16 | 確認済み | `git log --all` の全コミットに `.env` 系・`.dev.vars`・`.apicall_session` がない。`scripts/check.sh` でも毎回確認 |
| 17 | 未確認（本番） | GCP の予算アラート |
| 18 | 未確認（本番） | Go は本番でテスト用キーなら起動しない（`TestLoadFrom_Invalid`）。Next.js のサイトキーはビルド時の変数なので、本番の設定を T18 で確認する |
| 19 | 確認済み | 本番のイメージ（`api-prod`）の中身はアプリ本体の `/api` だけで、`apicall`・`devseed`・`createadmin` を含まない |
| 20 | 未確認（Phase 2） | お問い合わせフォームは Phase 2 |

- 本番の設定が必要なため確認できない項目: 1（本番の DevTools）、8（Neon の Data API）、9、11（本番の値）、17、18（本番の値）。Phase 2 で作るもの: 6（RSS・サイトマップ）、7、9、20。
- やったこと: 上の確認に加えて、E2E に「公開中の記事を非公開にすると公開側から消える」「本文の script が実行されない」を追加。Go に「認証コードだけの誤りも回数に数える」テストを追加。E2E のログインで Turnstile の読み込みを長めに待つようにした（workerd で初回に 30 秒を超えたことがあった）。
- 本番相当（`next start`・workerd）で E2E を動かす手順（ローカル確認用）: `docker run --rm --network container:<web-preview のコンテナ> -u $(id -u):$(id -g) -e HOME=/tmp -e E2E_BASE_URL=http://localhost:8787 --env-file backend/.env -v $PWD/frontend:/app -v 72mican_blog_web-node-modules:/app/node_modules -w /app mcr.microsoft.com/playwright:v1.66.1-noble npx playwright test`（先に `docker compose exec api go run ./cmd/devseed`）。
- 次回への申し送り: Phase 1 のループのタスクは完了。T18（本番環境の準備とデプロイ）は人が行う。

### 2026-12-28 00:29 T16 E2E テスト（[x] 完了）
- やったこと: Playwright（`frontend/playwright.config.ts`・`frontend/e2e/`）。`auth.setup.ts` で 1 回だけログインして `storageState` を使い回す（認証コードは `SEED_ADMIN_TOTP_SECRET` から計算。Turnstile はテスト用キー）。`post-lifecycle.spec.ts`: 下書きで作成 → 公開側に出ないこと → 今すぐ公開 → 一覧と記事ページに表示 → 削除（確認ダイアログ）→ 公開側から消える。`redirect.spec.ts`: 未ログインで `/admin`・`/admin/posts/new` → `/admin/login`。compose に profile `e2e` の `e2e-seed`（devseed で管理者とサンプル記事を用意し、認証コードの使用記録とログインの失敗記録を消す）と `e2e`（公式イメージ v1.66.1、`network_mode: service:web` で `localhost:3000` を開く）。CLAUDE.md のコマンド表に追記。
- 確認: `docker compose --profile e2e run --rm e2e` で 4 件が通る（続けて 2 回実行しても通る）。`scripts/check.sh` が通る。
- 判断したこと: 開発サーバー（next dev）は `notFound()` でもステータス 200 を返すことがあるので、E2E では「ページが見つかりません」の表示で確かめる（本番のビルドで 404 になることは T12・T15 で `next start`・workerd で確認済み）。E2E は CI には入れていない（DB・Go・Next.js を全部起動する必要があるため。必要なら後で追加する）。
- 次回への申し送り: T17（リリース前チェックリストのうちローカルで確かめられるもの）。

### 2026-12-28 00:24 T15 CI と Workers 向けビルドのサイズ確認（[x] 完了）
- やったこと: `open-next.config.ts`・`wrangler.jsonc`・`.dev.vars.example`、`npm run build:worker`（OpenNext のビルド）・`npm run size:worker`（`scripts/check-worker-size.mjs`。wrangler の dry-run の出力を gzip して測る。2.5MiB で警告、3MiB で失敗）・`npm run preview`。compose の `web-preview`（profile `prod`、OpenNext でビルドして workerd で動かす、localhost:8787、Go は `api-prod`）。`frontend/Dockerfile` に CA 証明書を追加（workerd が HTTPS で外に接続するため）。`.github/workflows/backend-ci.yml`（`CHECK_ONLY=backend scripts/check.sh`、govulncheck、本番のイメージのビルド）・`frontend-ci.yml`（`CHECK_ONLY=frontend scripts/check.sh`、OpenNext のビルドとサイズ）。`scripts/check.sh` に `CHECK_ONLY`（backend / frontend だけ）と、コンテナに UID・GID を渡す処理を追加。
- 確認: コンテナの中で OpenNext のビルドが通り、圧縮後 1.34 MiB（上限 3 MiB）。`docker compose --profile prod up` で `localhost:8787` のトップページ・記事・タグが 200、存在しない記事が 404、`/admin` → `/admin/login`（`proxy.ts` が OpenNext 上でも動く）、`/page/1` → `/`。actionlint でワークフローの YAML にエラーなし。
- 判断したこと: CI はローカルと同じ `scripts/check.sh` をそのまま使う（ローカルと CI でチェックがずれないように）。デプロイのワークフローはまだ作らない。
- 次回への申し送り: T16（E2E）。`web` と同じネットワークから Playwright を動かす。ログインには devseed の管理者を使い、TOTP の秘密の値からコードを計算する。

### 2026-12-28 00:18 T14 管理画面（記事・タグ）（[x] 完了）
- やったこと: ダッシュボード（`/admin`。`?status=` の絞り込み・ページ送り、ステータスのバッジ、予約中は「予約: 日時」、編集・削除・公開ページ・非公開にする・再公開する。削除と公開の切替は確認ダイアログ）、記事の作成・編集（React Hook Form + zod。`schemas/postFormSchema.ts` は Server Action でも使う。公開設定は状態遷移図にある遷移だけ選べる、予約日は選べる最初の日を `min` に、公開日時は JST で入力して UTC で送る、保存ボタンの文言、公開中の記事を非公開・下書きにするときの確認、未保存で離れるときの確認、`updated_at` による楽観ロック、Go の項目つきエラーを項目の下に表示）、タグ管理（追加・その場で編集・削除の確認）、`actions/posts.ts`・`actions/tags.ts`（Cookie のトークンを Go に渡す、Go が認めなければログイン画面へ、成功時に `updateTag`）、`apis/adminPosts.server.ts`・`apis/adminTags.server.ts`。backend: 予約中で絞り込んだ一覧を公開予定日時の早い順にした（設計/03 A-02）。`request.ts` は 409 でも項目（`details`）を返すようにした（slug の重複と別の画面での更新を見分けるため）。
- 確認: フォームのバリデーションのテスト（スキーマ・画面の表示）、Server Action が設計/08 §3.3 のタグを再検証するテスト（作成: posts・tags、更新: posts・tags・旧 slug・新 slug、ステータス変更: 前後どちらかで表示されていたときだけ、削除: posts・tags・post:slug、タグの作成・更新・削除: tags・posts・post-details、失敗時は再検証しない）、JST の変換・予約で選べる最初の日・slugify・選べるステータスのテスト（全 151 件）。`next start` で、実際のセッション（devseed の管理者で Go にログイン）の Cookie を付けて `/admin`・絞り込み・作成・編集・タグの画面が 200、管理画面の script に nonce が付く。
- 判断したこと: 上の「要確認」の 3 点。記事の作成に成功したら編集画面へ移る（設計/03 の遷移図どおり）。
- 次回への申し送り: T15（CI・Workers 向けビルド）。実際のブラウザでの操作は T16 の E2E で確かめる。

### 2026-12-28 00:12 T13 ログイン画面と proxy（[x] 完了）
- やったこと: ログイン画面（`(auth)/admin/login`。`useActionState` + Server Action、Turnstile は `@marsidev/react-turnstile`）、`lib/session.ts`（`__Host-session` Cookie: HttpOnly・Secure・SameSite=Lax・Path=/、期限は Go の `expires_at`）、`lib/clientIp.ts`（`CF-Connecting-IP` だけを信じる）、`apis/auth.server.ts`、`schemas/loginSchema.ts`、ログアウト（`actions/auth.ts`）、`lib/auth.ts` の `requireAdmin`（Go の me でセッションを確認、だめならログイン画面へ）、管理画面のレイアウト（サイドメニュー・loading・error）、`proxy.ts`（`/admin/*`: Cookie がなければログイン画面へ、CSP・`X-Robots-Tag: noindex`・`Cache-Control: private, no-store`）、`lib/csp.ts`、`next.config.ts` の headers（公開画面の CSP、nosniff・Referrer-Policy・Permissions-Policy・HSTS）。shadcn/ui の部品（input・label・card・alert・table・badge・alert-dialog など）を追加。
- 確認: proxy のテスト（未ログインで `/admin`・`/admin/posts/new` などを開くとログイン画面へ、ログイン画面はそのまま・nonce なし、Cookie があれば nonce つきの CSP、nonce が毎回変わる、空の Cookie は未ログイン）。ログインフォームのテスト（送る値、数字以外を受け付けない、失敗時に認証コードを空にして Turnstile をやり直す・パスワードは残す、項目ごとのエラー）。Server Action のテスト（入力エラーなら Go を呼ばない、成功で Cookie を保存して `/admin` へ、失敗のメッセージを統一）。`next start` で `/admin` → 307 `/admin/login`、不正なトークンの Cookie でもレイアウトの確認でログイン画面へ、公開画面とログイン画面・管理画面の CSP とヘッダー。
- 判断したこと: ログイン画面の CSP（上の「要確認」）。フォームは React がフォームを空にしないよう `onSubmit` から送る。ログイン後の移動先は常に `/admin`（`?next=` は付けない。外部への移動に使われないように）。
- 次回への申し送り: 実際のブラウザでのログインは T16 の E2E で確かめる。管理画面のページでは `requireAdmin()` でトークンを取り、`apis/*.server.ts` に渡す。

### 2026-12-28 00:08 T12 公開画面（[x] 完了）
- やったこと: トップ・ページ送り（`/page/[n]`）・記事詳細・タグ一覧・タグ別一覧・About・404・エラー画面（`(public)/error.tsx`・`global-error.tsx`）・`robots.ts`。`apis/posts.server.ts`・`apis/tags.server.ts`（キャッシュタグ `posts` / `tags` / `post:{slug}` / `post-details`、一覧系は `revalidate: 3600`）、`constants/cacheTags.ts`、`PostBody`（`dangerouslySetInnerHTML` はここだけ）、プロモーション表示（一覧の PR バッジ・記事のタイトル直下）、OGP・canonical、本文の CSS（chroma の github スタイルを Go から生成）。`cmd/devseed`（ローカル用の管理者とサンプルの記事）。
- 確認: コンポーネント・関数のテスト（76 件）。`next start`（本番モード）で、`/`・記事・タグ・About が 200、`/page/1` → `/` に 308、範囲外のページ・形式の違う slug・存在しない slug・下書き・存在しないタグは 404。存在しない slug・下書きの記事では Go の記事詳細 API を呼ばない（Go のログで確認。slug 一覧だけを使う）。ビルドは Go と秘密の値なしで通る。ルートレイアウトと `(public)` で動的 API を使っていない。
- 判断したこと:
  - ビルド時に Go を呼ばない作り（上の「要確認」）。
  - 記事詳細の `generateMetadata` も同じ `loadPublicPost`（slug 一覧で確認してから詳細を取る）を使う（最初の作りでは `generateMetadata` が存在しない slug でも Go を呼んでいたのを直した）。
  - Web フォントなし・日付は JST で表示（`utils/formatDate.ts`）。更新日は公開日と日付が違うときだけ表示。
  - タグ一覧の取得には `tags` と `posts` の両方のタグを付けた（記事の公開・非公開で記事数が変わるため）。
- 次回への申し送り: T13（ログイン画面と proxy）。ローカルの管理者は `docker compose exec api go run ./cmd/devseed` で作れる（認証コードは `SEED_ADMIN_TOTP_SECRET` から計算する）。

### 2026-12-27 23:51 T11 Go の呼び出し共通関数（署名付き fetch）（[x] 完了）
- やったこと: `lib/hmac.ts`（Web Crypto API で SHA-256・HMAC-SHA256）、`lib/request.ts`（`server-only`。署名・`Authorization`・`X-Forwarded-Client-IP`・タイムアウト 10 秒・Result 型への変換）、`types/result.ts`（`ok` / `err`）。compose の `web` に `backend/testdata` を読み取り専用でマウントした。
- 確認: `backend/testdata/hmac_vectors.json` の 6 件すべてで Go と同じ署名文字列・署名になる。送る本文と署名の対象が同じ、セッション付きは `force-cache` を指定しても `no-store`・タグなし、公開系は指定どおりのキャッシュとタグ、204 の扱い、`VALIDATION_ERROR` は `details` つき、`INVALID_SIGNATURE`・5xx・JSON でない応答は `INTERNAL_ERROR`、通信エラーは `NETWORK_ERROR`、Go のメッセージを画面用のメッセージにしない。web コンテナから起動中の Go に同じ署名コードで送り 200、誤った署名は 401。
- 判断したこと:
  - `request` は成功時にレスポンスの JSON 全体（`{ data, meta }` など）を返す。`data` を取り出すのは `apis/*.server.ts` で行う。
  - エラーの `message` はコードごとの固定の文言（Go のメッセージは出さない）。`INVALID_CREDENTIALS`（ログイン失敗）・`PAYLOAD_TOO_LARGE` も Result のコードに加えた（設計/08 §4 の表にないもの）。
  - テストのために `request` の 3 番目の引数で接続先・鍵・fetch・時刻を差し替えられるようにした（省略時は `lib/env.ts` の値）。
- 次回への申し送り: T12（公開画面）。`apis/posts.server.ts` などから `request` を呼び、キャッシュタグを付ける（設計/08 §3）。

### 2026-12-27 23:49 T10 frontend の雛形（[x] 完了）
- やったこと: create-next-app（Next.js 16.5.3、TypeScript、App Router、`src/`、Tailwind CSS 4）をコンテナの中で作り、shadcn/ui（`components/ui`・`lib/utils.ts`）、Prettier、ESLint（`eslint-config-prettier`、`type` に統一するルール）、Vitest + React Testing Library（jsdom）、zod の `lib/env.ts`（サーバー用と `NEXT_PUBLIC_` 用、`server-only`）と `.env.local.example`、`.node-version`、`frontend/Dockerfile`（`node:26.15.1-trixie-slim`）、compose の `web`（`./frontend` をマウント、`node_modules`・npm のキャッシュは volume、PC の UID、`API_BASE_URL=http://api:8080`、127.0.0.1:3000）。`@opennextjs/cloudflare`・`wrangler` も入れた（設定は T15）。
- 確認: `docker compose up -d web` で `localhost:3000` が 200（`lang="ja"`・仮のトップページ）。`scripts/check.sh` で format:check・lint・typecheck・test・build を含む 11 件が通る。env の検証のテスト（足りない値・形式の違う値はエラー、エラーに値を出さない）。
- 判断したこと:
  - create-next-app 16.5 の初期設定は `cacheComponents: true` だったので外した（設計/08 §1「`use cache` は使わない」）。
  - Web フォント（`next/font/google` の Geist）は使わず、端末のフォント（日本語のフォントを含む）にした。ビルド時に外部から取得しないため。
  - npm 11 は依存のインストールスクリプトを許可制にしている。wrangler が使う `esbuild` と `workerd` だけを `package.json` の `allowScripts` で許可した（バージョンを上げたら許可し直す）。
  - `lib/env.ts` は読み込み時ではなく最初に使うときに検証する（秘密の値のない環境でも build できるように）。
  - `typecheck` は `next typegen && tsc --noEmit`（`LayoutProps` などの型を作ってから確認する）。
  - Next.js が作る `frontend/AGENTS.md` は、`next dev` が作り直すので Git に入れた。
- 次回への申し送り: T11（`lib/request.ts`）。`backend/testdata/hmac_vectors.json` を Vitest から読む。`server-only` はテストでは空のモジュールに置き換えている（`vitest.config.mts`）。

### 2026-12-27 23:45 T09 ローカル確認用コマンド（[x] 完了）
- やったこと: `cmd/apicall`（`internal/hmacsig` で署名して localhost の API を呼ぶ）。`-d`（`@ファイル` は 1 バイトも変えずに送る）・`-ip`・`-token`・`-v`。ログインに成功したらトークンを `.apicall_session`（0600）に保存し、次から `Authorization` に付ける。ログアウトで消す。見本の本文 `testdata/post.json`。
- 確認: 送り先の確認（localhost・127.0.0.1・::1 だけ。`localhost.example.com`・`127.0.0.2`・`api`・ユーザー情報つき・パスつきは拒否）、localhost 以外なら何も送らずに止まる、`APP_ENV=production` では動かない、テスト用サーバーで署名が検証を通る・本文が変わらない・トークンの保存と送信と削除、`-v` でもトークンを表示しない、秘密鍵を `.env` から読む。起動中の API で、署名付きの公開 API が 200、ログインなしの管理 API が 401、`APICALL_BASE_URL=https://example.com` はエラー。
- 判断したこと:
  - 秘密鍵は環境変数 `API_HMAC_SECRETS`（compose の api は `backend/.env` を読み込む）、なければカレントディレクトリの `.env` から読む。
  - 実行は `docker compose exec api go run ./cmd/apicall …`（起動中の api コンテナの中なので localhost:8080 に届く。`docker compose run` だと別のコンテナになり届かない）。設計/09 §2.2 の例は `go run` だけなので、人が直すときに追記を検討。
  - HTTP のエラー（4xx・5xx）でもコマンドは正常終了にした（レスポンスを見るための道具なので）。
- 次回への申し送り: T10（frontend の雛形）から Next.js。web の Dockerfile・compose のサービスもここで作る。

### 2026-12-27 23:43 T08 管理 API（記事・タグ）（[x] 完了）
- やったこと: API-M01〜M05・M14（記事の一覧・取得・作成・更新・削除・ステータス変更）、API-M06〜M09（タグの一覧・作成・更新・削除）。保存時に `internal/markdown` で `body_html` を作る。記事とタグの紐づけは 1 トランザクションで置き換える。
- 確認: 未ログインは 401。作成（`body_html` の生成、生の HTML を出さない、概要の自動生成、タグの重複をまとめる、`has_promotion`、公開側に出る）。入力の検証（タイトル・slug の形式・作成時の非公開・予約日なし・過去の予約日・存在しないタグ・概要と本文の長さ）は 400、slug の重複は 409。予約は「予約日 7:00 JST」の UTC になり、公開側に出ない。更新（旧 slug と表示状態を返す、公開日時を引き継ぐ、古い `updated_at` は 409、`updated_at` なしは 400、published → scheduled は 400、存在しない ID は 404）。ステータス変更（非公開 → 再公開で元の公開日時、draft → private は 400、`was_visible` / `is_visible`、古い `updated_at` は 409）。削除と一覧の絞り込み・ページ分け。タグの重複は 409、削除済みは 404。
- 判断したこと:
  - 記事更新（PUT）でもステータスを変えられるが、状態遷移図（`設計/01` §3.3）にない遷移は 400 にした（ステータス変更 API と同じルール）。
  - 記事更新・削除のレスポンスに、キャッシュの再検証（`設計/08` §3.3）に使う `previous_slug`・`was_visible`・`is_visible`（削除は `slug`・`was_visible`）を含めた。設計書のレスポンス例にはない項目。
  - 管理 API のタグ一覧は、記事数を全ステータスで数える（公開側の API-P04 は公開中の記事だけ）。
  - `:id` が UUID の形式でなければ DB を呼ばずに 404。
  - 新しい環境変数: `SPONSORED_DOMAINS`（任意、カンマ区切り）。
- 次回への申し送り: T09（ローカル確認用コマンド）。

### 2026-12-27 23:38 T07 ログイン・ログアウト・セッション（[x] 完了）
- やったこと: API-A01 ログイン（Turnstile → 失敗回数の確認 → パスワード → 認証コード → 使った時間枠の記録 → 試行の記録 → セッション作成）、API-A02 ログアウト、API-A03 me、`middleware.RequireSession`（`/api/v1/admin/*`）、`internal/turnstile`（siteverify の呼び出し）、セッショントークン（32 バイトの乱数、DB には SHA-256 だけ）。
- 確認: ログイン → me → ログアウト → me が 401。DB にトークンそのものが保存されない。パスワードの誤り・コードの誤り・存在しないメールが同じ応答（401・同じ本文）。同じコード・前の時間枠のコードは使えない。メール・IP それぞれの失敗回数の上限で 429（正しい入力でも）、期間を過ぎれば再びログインできる。Turnstile の失敗は 400。入力の検証は 400。無操作の期限切れ・絶対期限切れ・形式の違うトークンは 401。使うたびに無操作の期限が延びる。
- 判断したこと:
  - ログイン制限の値は必須の環境変数にした（既定値をコードに置かない）。
  - 存在しないメールでも、起動時に作ったダミーのハッシュで同じ計算をする（存在を処理時間で推測させない）。
  - 失敗の理由（どれが違ったか）はレスポンスに出さず、リクエストのログの `error` にだけ残す。
  - 最終利用日時の更新は 1 分に 1 回まで（リクエストのたびに DB に書かない）。ログインのときに、その管理者の期限切れのセッションを消す。
  - 本番（`APP_ENV=production`）で Turnstile のテスト用キーが設定されていたら起動しない。そのため compose の `api-prod` は `APP_ENV=development` で動かす（イメージは本番と同じ）。
  - 新しい環境変数: `TOTP_ENCRYPTION_KEY`・`TURNSTILE_SECRET_KEY`・`LOGIN_*`（必須）、`ARGON2_*`（任意。`createadmin` と同じ値にする）。
- 次回への申し送り: T08（管理 API）は `middleware.SessionUser(c)` でログイン中の管理者を取れる。管理 API は `/api/v1/admin` のグループ（`RequireSession` 付き）に追加する。

### 2026-12-27 23:34 T06 管理者の作成 CLI（パスワード + TOTP）（[x] 完了）
- やったこと: `internal/auth`（argon2id のハッシュと検証、AES-256-GCM で TOTP の秘密の値を暗号化、TOTP の生成と検証（前後 1 枠、一致した時間枠を返す））、`repository/admin.go`、`service/adminsetup.go`、`cmd/createadmin`（パスワードは表示せずに入力、QR コードと文字列を表示、コードを確かめてから登録。`-reset-totp` で作り直して全セッションを削除）。
- 確認: 管理者の作成（メールは小文字、パスワードのハッシュ、`totp_secret` は平文でなく復号すると表示した値になる、`totp_last_step` に初期設定のコードの枠を保存）、2 人目は作れない、短いパスワード・確認の不一致・誤ったコード・不正なメールでは作られない、TOTP の再設定で秘密の値が変わりセッションが消える、誤ったコードでは変わらない。暗号文の改ざん・別の鍵では復号できない。
- 判断したこと:
  - 初期設定で確かめたコードの時間枠を `totp_last_step` に保存し、同じコードでログインさせない。
  - 暗号文には用途（`admin_users.totp_secret`）を結びつけ、`v1:` の接頭辞で形式を区別する（将来の鍵の入れ替えに備える）。
  - パスワードの検証は、ハッシュに書かれたパラメータを使う（設定を変えても既存のハッシュを検証できる）。細工されたハッシュでメモリを使い果たさないよう、パラメータに上限を設けた。
  - 新しい環境変数: `TOTP_ENCRYPTION_KEY`（必須、64 桁 hex）、`ARGON2_*`（任意）。
- 次回への申し送り: T07 のログインでは `auth.ValidateTOTP` が返す時間枠で `totp_last_step` を更新する（更新件数で使い回しを判定）。ローカルでの管理者の作成: `docker compose run --rm api go run ./cmd/createadmin -email <メール> -name <表示名>`。

### 2026-12-27 23:30 T05 公開 API（[x] 完了）
- やったこと: API-P01 記事一覧（`page`・`per_page`・`tag`）、API-P02 記事詳細、API-P03 タグ一覧（公開記事数つき）、API-P05 slug 一覧、`/api/v1/healthz/db`。`internal/model`・`repository`（pgx で SQL を直接書く）・`service`・`handler` の層に分けた。接続プール（最小 0・起動時に接続しない・使われていない接続は早めに閉じる）。ハンドラのエラーはレスポンスに出さずログにだけ残す。
- 確認: 実際の DB と署名付きリクエストで、下書き・非公開・公開日時前の予約・日時のある下書きが一覧／詳細（404）／slug 一覧／タグ数に出ないこと、公開日時を過ぎた予約は出ること、詳細に `body_markdown` が含まれないこと、ページ送り（範囲外は空）、タグでの絞り込み（存在しないタグは空）、不正なクエリは 400、署名なしは 401。
- 判断したこと:
  - SQL は sqlc を使わず pgx で直接書いた（クエリが少なく、生成の手順を増やさないため）。必要になったら sqlc に移す。
  - タグ一覧は公開記事が 1 件以上あるタグだけを返す（公開前の記事のタグから話題を推測されないように。Next.js のタグ別一覧の 404 判定にもそのまま使える）。
  - 存在しないタグで絞り込んだ一覧は 404 ではなく空の一覧にした。
  - `page` は 1〜100000、`per_page` は 1〜50。範囲外は 400。
  - 新しい環境変数: `DB_MAX_CONNS`（既定 4）、`DB_MAX_CONN_IDLE_TIME`（既定 1m）、`MEDIA_PUBLIC_BASE_URL`（Phase 2。空なら画像の URL は null）。
- 次回への申し送り: T06（管理者の作成 CLI）。

### 2026-12-27 23:27 T04 Markdown の変換とサニタイズ（[x] 完了）
- やったこと: `internal/markdown`（goldmark + GFM → 見出しの id → chroma の色付け（class で出力）→ 外部リンクの rel → bluemonday）、`Excerpt`（Markdown の記号を除いた本文の先頭 120 文字。概要が空のときに使う）。
- 確認: GFM（表・取り消し線・タスクリスト・自動リンク）、コードの色付けが class で出る、見出しの id（日本語・重複・記号だけ）、外部リンク／アフィリエイト／内部リンク／mailto の rel、画像。`<script>`・`onerror`・`onclick`・`javascript:`（大文字・文字参照）・`data:`・`vbscript:`・iframe・style・svg・form・HTML コメントが残らないこと。100,000 文字の上限。
- 判断したこと:
  - 見出しの id は `h-` で始める（ページの他の要素の id とぶつからないように）。日本語はそのまま残す。
  - 言語の指定がないコードブロックは色付けしない（推測しない）。
  - アフィリエイトのドメインは `Options.SponsoredDomains` で渡す（サブドメインも対象）。環境変数との接続は記事の保存処理（T08）で行う。
  - タスクリストのチェックボックスは表示用として `input type=checkbox disabled` だけ許可した。
- 次回への申し送り: コードの色付けの CSS は Next.js 側（T12 の `PostBody`）で用意する（chroma の class 名を使う）。

### 2026-12-27 23:25 T03 HMAC 署名の検証（[x] 完了）
- やったこと: `internal/hmacsig`（署名対象の組み立て・署名・定数時間の検証・タイムスタンプの確認）、`middleware/hmac.go`（`/api/v1` に適用）、`middleware/bodylimit.go`（1MB を超えたら 413）、`backend/testdata/hmac_vectors.json`（テストベクタ 6 件。Go とは別に Python の標準ライブラリで計算した値）。エラーレスポンスを `internal/apierror` に移した（middleware と handler の両方から使うため）。
- 確認: テストベクタと同じ署名になる。正しい署名・旧シークレット（ローテーション中）は通る。署名なし・誤った鍵・期限切れ・未来すぎる・クエリ／メソッド／本文の改ざん・hex でない署名は 401 で、理由は返さない。本文が大きすぎると 413（Content-Length がなくても止まる）。
- 判断したこと: 鍵はシークレットの文字列（hex）をデコードせずに使う（Next.js 側は TextEncoder で文字列のまま鍵にするため、両側でそろえる）。検証はどの鍵で一致したかを時間で漏らさないよう、すべての鍵で計算する。
- 次回への申し送り: T11（Next.js の署名）は `backend/testdata/hmac_vectors.json` を読んで同じ署名になることを確認する。

### 2026-12-27 23:23 T02 ローカル DB とマイグレーション（[x] 完了）
- やったこと: `backend/migrations/000001_init.{up,down}.sql`（`設計/05` §8 の DDL。Phase 2 のテーブルも含む）、`migrations.go`（SQL の埋め込み）、`backend/localdb/init.sh`（ローカルの `blog_api` ロールを作る）、`scripts/migrate.sh`（`api` コンテナの中の migrate で up / down / version）、`internal/testutil`（テストごとに使い捨てのデータベースを作ってマイグレーションする）。開発段階のイメージに migrate v4.20.1 を追加。
- 確認: up → down → up が通るテスト、`blog_api` で DML はできて DDL（CREATE / DROP / ALTER、public への作成）はできないテスト、制約（メールの小文字、スラッグの形式、公開日時の必須、ステータス）と `updated_at` のトリガーのテスト。`scripts/migrate.sh up` で開発用の DB に 9 テーブルができた。
- 判断したこと:
  - 本番と同じく、アプリは `blog_api`（DML のみ）、マイグレーションは所有者ロールで実行する。ローカルの接続文字列は compose に書く（ローカル専用の値）。
  - repository のテストは compose の `db` に、テストごとの使い捨てデータベース（`test_<ランダム>`）を作って使う。開発用の `blog` とは分かれ、テストを並列に動かしてもぶつからない。`TEST_DATABASE_URL` がなければ DB のテストは飛ばす（`scripts/check.sh` では必ず設定される）。
  - Go のキャッシュ（`GOPATH`）を volume の `/cache/go` に置いた（PC のユーザーの UID で書けるように）。
  - `scripts/check.sh` の `docker compose` の進行表示を消した（`--progress quiet`）。
- 次回への申し送り: 既存の DB の volume は `blog_api` ロールがない状態で作られていることがある。その場合は `docker compose down -v` で作り直す。

### 2026-12-27 23:20 T01 backend の雛形（[x] 完了）
- やったこと: `go.mod`（Go 1.27）、Gin のサーバー（`/healthz`、存在しないパスは 404 のエラー形式、終了シグナルで正常に止まる）、`internal/config`（環境変数の読み込みと検証）、`log/slog` の JSON ログ（リクエスト ID、クエリ文字列は書かない）、`.env.example`、`backend/Dockerfile`（dev / build / runtime）、`.air.toml`、`.golangci.yml`、`docker-compose.yml`（db・api・api-prod）。
- 確認: `docker compose up -d api` → `localhost:8080/healthz` 200、`docker compose --profile prod up -d api-prod` → `localhost:8081/healthz` 200。本番イメージは約 17MB、中身は `/api` だけ。`scripts/check.sh` がコンテナの中で 5 件すべて通った。
- 判断したこと: 設定は T01 の時点で使うもの（PORT・APP_ENV・DATABASE_URL・API_HMAC_SECRETS・セッションの期限・予約の公開時刻）だけ。ほかの環境変数は使うタスクで足す。HMAC のシークレットは 64 桁 hex で最大 2 つ（現行,旧）を検証する。405 は返さず 404 にする。
- 次回への申し送り: T02（DB とマイグレーション）。開発段階のイメージに `migrate` を足す。

### 2026-12-27 ループの準備
- `CLAUDE.md`、`loop/`、`scripts/check.sh`、`scripts/loop.sh`、`.githooks/pre-commit`、`.claude/settings.json`（ループが確認なしで使ってよいコマンドと禁止するコマンド）を用意した。
- ローカル環境は Docker Compose に統一する（`設計/02` §6.1）。T00（Docker の確認）は完了。
- 次回への申し送り: T01 から始める。最初の T01 で `docker-compose.yml` と `backend/Dockerfile` を作るまでは、Go のチェックはコンテナで動かない（`scripts/check.sh` は `backend/go.mod` と `docker-compose.yml` をそろえて作る前提）。
