# 72mican_blog

個人ブログ（管理者 1 名だけが投稿し、誰でも閲覧できる）のモノレポです。

| 部分 | 技術 | 本番の動かし先 |
|--|--|--|
| フロントエンド（`frontend/`） | Next.js 16（App Router・TypeScript）。Go を呼ぶ BFF を兼ねる | Cloudflare Workers（OpenNext） |
| バックエンド（`backend/`） | Go + Gin | Cloud Run |
| DB | PostgreSQL 18 | Neon |

ブラウザは Next.js だけにアクセスし、Next.js が HMAC 署名を付けて Go を呼びます。設計書は [`設計/`](./設計/README.md) にあります。

## 必要なもの

ローカル環境はすべて **Docker Compose** で動かします。PC に Go・Node.js を入れる必要はありません。

| もの | 条件 |
|--|--|
| OS | Linux・macOS・Windows（WSL2） |
| Docker | Docker Engine または Docker Desktop。**Compose v2.24 以上**（`docker compose version` で確認） |
| Git | 何でもよい |
| openssl | 秘密の値を作るのに使う（`scripts/setup-env.sh`） |
| 認証アプリ | Google Authenticator など（管理画面へのログインに TOTP を使う） |
| インターネット接続 | イメージの取得と、ログイン画面の Cloudflare Turnstile の読み込みに必要 |

使うポート（すべて `127.0.0.1` だけで待ち受け）:

| ポート | サービス | 起動するとき |
|--|--|--|
| 3000 | `web`（Next.js の開発サーバー） | 常に |
| 8080 | `api`（Go。保存すると自動で再起動） | 常に |
| 5432 | `db`（PostgreSQL） | 常に |
| 8081 | `api-prod`（本番と同じイメージの Go） | `--profile prod` |
| 8787 | `web-preview`（workerd で動かす本番相当の Next.js） | `--profile prod` |

## 初回のセットアップ

```bash
git clone git@github.com:72-mikan/72mican_blog.git
cd 72mican_blog

# 1. コミット前に全チェックを実行するフックを有効にする（クローンごとに 1 回）
git config core.hooksPath .githooks

# 2. ローカル用の秘密の値のファイルを作る（backend/.env・frontend/.env.local・frontend/.dev.vars）
#    値はその場で乱数から作る。Git には入らない
scripts/setup-env.sh

# 3. 起動する（初回はイメージの作成と npm ci で数分かかる）
docker compose up -d --build

# 4. DB のテーブルを作る
scripts/migrate.sh up

# 5. ローカル用の管理者とサンプル記事を作る
docker compose exec api go run ./cmd/devseed -posts
```

起動したら次の URL を開きます。

| URL | 内容 |
|--|--|
| http://localhost:3000 | 公開側（記事一覧） |
| http://localhost:3000/admin | 管理画面（ログイン画面へ移る） |
| http://localhost:8080/healthz | Go の死活確認 |

### 管理画面へのログイン

`devseed` が作る管理者の情報は `backend/.env` にあります。

| 入力欄 | 値 |
|--|--|
| メールアドレス | `SEED_ADMIN_EMAIL`（既定は `admin@example.com`） |
| パスワード | `SEED_ADMIN_PASSWORD` |
| 認証コード | `SEED_ADMIN_TOTP_SECRET` を認証アプリに登録したときに表示される 6 桁 |

認証アプリでは「セットアップキーを入力」を選び、`SEED_ADMIN_TOTP_SECRET` の値を入力します（種類は時間ベース）。ローカルの Turnstile はテスト用のキーなので、チェックは自動で通ります。

自分で決めたパスワードの管理者を QR コードで作りたいときは `createadmin` を使います。

```bash
docker compose run --rm api go run ./cmd/createadmin -email you@example.com -name yourname
```

## ふだん使うコマンド

| 目的 | コマンド |
|--|--|
| 起動 / 停止 | `docker compose up -d` / `docker compose down` |
| DB のデータも消して停止 | `docker compose down -v` |
| ログを見る | `docker compose logs -f api web` |
| **全チェック（コミット前に自動で実行される）** | `scripts/check.sh` |
| 速いチェック（frontend の build を省く） | `FAST=1 scripts/check.sh` |
| backend だけ / frontend だけチェック | `CHECK_ONLY=backend scripts/check.sh` / `CHECK_ONLY=frontend scripts/check.sh` |
| Go のテスト | `docker compose run --rm -T api sh -c 'go test ./...'` |
| Next.js のテスト | `docker compose run --rm -T --no-deps web sh -c 'npm run test'` |
| マイグレーション | `scripts/migrate.sh up` / `down 1` / `version` / `create <名前>` |
| 署名付きで Go の API を呼ぶ | `docker compose exec api go run ./cmd/apicall GET /api/v1/posts`（[設計/09](./設計/09_ローカル動作確認.md)） |
| npm のパッケージを追加する | `docker compose run --rm -T --no-deps web sh -c 'npm install <パッケージ>'` |

Go・Node.js のコマンドは PC で直接実行せず、上のようにコンテナの中で実行します。

### 本番相当の確認（workerd）

```bash
docker compose --profile prod up -d --build
```

`api-prod`（本番と同じ distroless イメージの Go、`localhost:8081`）と `web-preview`（OpenNext でビルドして workerd で動かす Next.js、`localhost:8787`）が起動します。`web-preview` は起動のたびにビルドするので、開けるまで 1〜2 分かかります。

Workers 向けビルドのサイズ（無料プランの上限は圧縮後 3MiB）は次で測れます。

```bash
docker compose run --rm -T --no-deps web sh -c 'npm run build:worker && npm run size:worker'
```

### E2E テスト（Playwright）

```bash
docker compose up -d
docker compose --profile e2e run --rm e2e
```

`e2e-seed` が `devseed` を実行して管理者を用意し、Playwright が `localhost:3000` でログイン → 記事の作成 → 公開 → 公開側に表示 → 非公開 → 削除を確かめます。

## ディレクトリ構成

```
.
├── frontend/          Next.js（src/app にページ、src/actions に Server Actions、src/lib/request.ts が Go の呼び出し）
├── backend/           Go（cmd/ にコマンド、internal/ に本体、migrations/ に SQL）
├── docker/            Docker 関係一式（compose.yaml・Dockerfile・DB の初期化）→ docker/README.md
├── scripts/           check.sh（全チェック）・migrate.sh・setup-env.sh・loop.sh
├── loop/              自律開発ループのタスク一覧と記録
├── 設計/              設計書（実装の正）
├── .github/workflows/ CI（backend-ci・frontend-ci）
└── compose.yaml       Docker Compose の入口（docker/compose.yaml を読み込む）
```

詳しくは [設計/07 ディレクトリ構成・開発規約](./設計/07_ディレクトリ構成・開発規約.md) を見てください。

## 開発の決まり

- `main` に直接コミットしない。作業ブランチ → PR → `main`
- コミットメッセージは Conventional Commits（`feat:` `fix:` `test:` `chore:` `docs:`）で、日本語で書く
- コミット時に `scripts/check.sh` が自動で実行され、失敗するとコミットは止まる（`--no-verify` は使わない）
- 秘密の値は `backend/.env`・`frontend/.env.local`・`frontend/.dev.vars` にだけ置く。新しい環境変数を足したら、見本（`*.example`）にダミー値で足す
- このリポジトリは公開です。本番の秘密の値や、攻撃の手がかりになる値（ログイン試行の回数制限など）は書かない

## うまく動かないとき

| 症状 | 確かめること |
|--|--|
| `docker compose up` で `env_file` の書き方のエラー | Compose が古い。v2.24 以上にする |
| ポートが使用中で起動しない | `ss -ltnp \| grep -E ':(3000\|8080\|5432)'` などで、ほかのプログラムが使っていないか確かめる |
| 画面が「読み込めませんでした」になる・Go のログに 401 | `backend/.env` の `API_HMAC_SECRETS` の先頭と `frontend/.env.local` の `API_HMAC_SECRET` が同じか。変えたら `docker compose up -d --force-recreate api web` |
| 記事が 1 件も出ない・500 になる | `scripts/migrate.sh up` と `devseed -posts` を実行したか |
| パスワードが正しいのにログインできない | 認証コードの誤りも同じメッセージになる。同じコードは 2 回使えない。次のコード（最大 30 秒後）を待つ。PC の時計がずれていないかも確かめる |
| ログインで 429（試行回数の上限） | しばらく待つか、`docker compose exec api go run ./cmd/devseed` で失敗の記録を消す |
| ファイルの持ち主が root になる | `docker/compose.yaml` はコンテナを PC と同じ UID・GID で動かす。`UID`・`GID` 環境変数が別の値になっていないか確かめる |
| 保存しても画面が変わらない（WSL・Docker Desktop） | `web` はポーリングで変更を検知している。`docker compose restart web` |
