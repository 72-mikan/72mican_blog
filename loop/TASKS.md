# タスク一覧（Phase 1・ローカルで完成させるまで）

印: `[ ]` 未着手 / `[~]` 途中 / `[x]` 完了 / `[!]` ブロック（理由は `PROGRESS.md` の「要確認」）
担当が「人」のタスクはループでは行わない。上から順に、依存タスクが完了したものを進める。
すべてのタスクの共通の完了条件: **`scripts/check.sh` が通る** / コミット済み / 非公開の設計書の内容を書き写していない。

---

## 準備

### [ ] T00 開発ツールを入れる（担当: 人）
- 内容: Go（最新の安定版）を入れる（例: `asdf plugin add golang && asdf install golang latest && asdf set -u golang latest`）。Docker が動くことを確認する
- 完了条件: `go version` と `docker compose version` が動く

## Backend（Go）

### [ ] T01 backend の雛形
- 依存: T00
- 参照: `設計/07` §1・§3・§4、`設計/06` §2.1・§4
- 内容: `go.mod`、Gin のサーバー、`/healthz`、環境変数の読み込み（`internal/config`）、`log/slog` の JSON ログ、`.env.example`（ダミー値）
- 完了条件: `go run ./cmd/api` で `/healthz` が 200 を返す。config のテストがある

### [ ] T02 ローカル DB とマイグレーション
- 依存: T01
- 参照: `設計/05`（§8 DDL）、`設計/02` §6
- 内容: `docker-compose.yml`（PostgreSQL）、`backend/migrations/` に Phase 1 のテーブル（`admin_users`・`admin_sessions`・`login_attempts`・`posts`・`tags`・`post_tags`。Phase 2 の `media`・`contacts`・`contact_blocks` も DDL 通りに作ってよい）、マイグレーションの実行方法
- 完了条件: 空の DB にマイグレーションの up / down が通る。repository のテストで使える DB の立ち上げ方（testcontainers など）が決まっている

### [ ] T03 HMAC 署名の検証
- 依存: T01
- 参照: `設計/06` §1.1、非公開「セキュリティ設計」§3、`設計/09` §2
- 内容: `internal/hmacsig`（署名の計算）、`internal/middleware/hmac.go`（検証、新旧 2 つのシークレット、タイムスタンプの期限）、`backend/testdata/hmac_vectors.json`（テストベクタ）
- 完了条件: 正しい署名・誤った署名・期限切れ・旧シークレットのテストが通る。署名なしは 401

### [ ] T04 Markdown の変換とサニタイズ
- 依存: T01
- 参照: `設計/04` §3、`設計/07` §3（goldmark・chroma・bluemonday）
- 内容: `internal/markdown`（Markdown → HTML、コードの色付けは CSS クラス、サニタイズ）
- 完了条件: GFM の表・コードブロックが変換される。`<script>`・`javascript:` の URL・イベント属性が消えるテストが通る

### [ ] T05 公開 API
- 依存: T02, T03, T04
- 参照: `設計/06` API-P01・P02・P03・P05、`設計/05` §9、`設計/01` §3.3（公開状態）
- 内容: repository / service / handler。公開中の判定は `status IN ('published','scheduled') AND published_at <= now()`
- 完了条件: 下書き・非公開・公開日時前の予約記事が一覧にも詳細にも出ない（詳細は 404）テストが通る。ページネーションのテストがある

### [ ] T06 管理者の作成 CLI（パスワード + TOTP）
- 依存: T02
- 参照: 非公開「セキュリティ設計」§5.1・§5.3、`設計/07` §1（`cmd/createadmin`）
- 内容: `cmd/createadmin`（argon2id でハッシュ化、TOTP の秘密の値を暗号化して保存、QR 表示、`-reset-totp`）
- 完了条件: 作成・TOTP 再設定のテストが通る。DB の `totp_secret` が平文でない

### [ ] T07 ログイン・ログアウト・セッション
- 依存: T05, T06
- 参照: `設計/06` API-A01〜A03、非公開「セキュリティ設計」§5、`設計/09` §7（Turnstile のテスト用キー）
- 内容: ログイン（パスワード + TOTP + 試行回数の制限 + Turnstile の検証）、ログアウト、`me`、セッションのミドルウェア（絶対期限・無操作期限）。**回数制限の値は環境変数から読む**
- 完了条件: パスワード誤り・コード誤り・コードの使い回し・回数超過（429）・期限切れセッション（401）のテストが通る。エラーメッセージが統一されている

### [ ] T08 管理 API（記事・タグ）
- 依存: T07
- 参照: `設計/06` API-M01〜M09・M14、`設計/01` §3.3
- 内容: 記事の CRUD（保存時に `body_html` を生成）、楽観ロック（409）、ステータス変更（許されない遷移は 400）、`has_promotion`、タグの CRUD。ステータス変更のレスポンスに `was_visible` / `is_visible`
- 完了条件: 各 API の正常系と主なエラー（未ログイン 401、楽観ロック 409、遷移 400、slug 重複）のテストが通る

### [ ] T09 ローカル確認用コマンド
- 依存: T07
- 参照: `設計/09` §2
- 内容: `cmd/apicall`（署名付きで localhost の API を呼ぶ。localhost 以外には送らない）
- 完了条件: localhost 以外の URL を拒否するテストが通る

## Frontend（Next.js）

### [ ] T10 frontend の雛形
- 依存: T00
- 参照: `設計/07` §1・§3・§5、`設計/08` §1・§9
- 内容: Next.js 最新安定版（TypeScript、App Router、`src/`）、Tailwind CSS + shadcn/ui、ESLint、Prettier、Vitest、`npm run format:check / lint / typecheck / test / build`、`lib/env.ts`（zod）、`.env.local.example`
- 完了条件: 上の 5 つのスクリプトがすべて通る

### [ ] T11 Go の呼び出し共通関数（署名付き fetch）
- 依存: T03, T10
- 参照: 非公開「セキュリティ設計」§3.2、`設計/08` §5〜7、`設計/07` §1（`lib/request.ts`）
- 内容: `lib/request.ts`（`server-only`、Web Crypto API で HMAC 署名、Result 型）、`types/result.ts`
- 完了条件: `backend/testdata/hmac_vectors.json` と同じ署名になるテストが通る

### [ ] T12 公開画面
- 依存: T05, T11
- 参照: `設計/03`（P-01〜P-06）、`設計/08` §2・§3（キャッシュタグ、存在しない slug の扱い）
- 内容: トップ・ページ送り・記事詳細・タグ一覧・タグ別一覧・About。`PostBody`（`body_html` の表示）、プロモーション表示
- 完了条件: コンポーネントテストが通る。ルートレイアウトと `(public)` で動的 API を使っていない。存在しない slug は Go を呼ばずに 404

### [ ] T13 ログイン画面と proxy
- 依存: T07, T11
- 参照: `設計/03` A-01、`設計/08` §7、非公開「セキュリティ設計」§5.2・§8（管理画面の CSP）
- 内容: ログイン（Turnstile、`useActionState`）、`__Host-session` Cookie、ログアウト、`proxy.ts`（`/admin/*` の楽観的リダイレクト + 管理画面の CSP nonce）
- 完了条件: 未ログインで `/admin` を開くとログイン画面に移るテストが通る

### [ ] T14 管理画面（記事・タグ）
- 依存: T08, T13
- 参照: `設計/03` A-02〜A-05、`設計/08` §2・§3.3
- 内容: ダッシュボード（絞り込み・削除・公開切替）、記事の作成・編集（React Hook Form + zod）、タグ管理。成功時に `updateTag` で再検証
- 完了条件: フォームのバリデーションのテストが通る。操作ごとに `設計/08` §3.3 のタグを再検証している

## 仕上げ

### [ ] T15 CI と Workers 向けビルドのサイズ確認
- 依存: T10, T08
- 参照: `設計/07` §1（`.github/workflows/`）、`設計/02` §3.1・§7
- 内容: `frontend-ci.yml`・`backend-ci.yml`。`@opennextjs/cloudflare` のビルドと圧縮後サイズの確認（2.5MiB で警告、3MiB で失敗）、`wrangler.jsonc`・`open-next.config.ts`
- 完了条件: ローカルで OpenNext のビルドが通り、サイズを表示できる。ワークフローの YAML が構文エラーなし（デプロイのワークフローはまだ作らない）

### [ ] T16 E2E テスト
- 依存: T12, T14
- 参照: `設計/08` §8
- 内容: Playwright で「ログイン → 記事作成 → 公開 → 公開側に表示 → 削除」と「未ログインで `/admin` → リダイレクト」
- 完了条件: ローカル（Docker の DB + Go + Next.js）で E2E が通る

### [ ] T17 リリース前チェックリストのうちローカルで確かめられるもの
- 依存: T16
- 参照: 非公開「セキュリティ設計」§11
- 内容: ローカルで確認できる項目をテストか手順で確認し、結果を `PROGRESS.md` に記録する（項目の文章は書き写さず「§11 の n 番」と書く）
- 完了条件: 確認できない項目（本番の設定が必要なもの）が `PROGRESS.md` に一覧になっている

### [ ] T18 本番環境の準備とデプロイ（担当: 人）
- 依存: T17
- 内容: Neon・Cloud Run・Cloudflare（Workers・R2・Turnstile）のアカウントと予算アラート、シークレットの設定、独自ドメインの取得（公開の数日前）、`設計/02` §3.1 の「OpenNext で確認すること」
