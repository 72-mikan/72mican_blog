# docker/

ローカル環境（Docker Compose）の定義と Dockerfile をまとめたディレクトリです。使い方はリポジトリの [README](../README.md) を見てください。

| ファイル | 内容 |
|--|--|
| `compose.yaml` | サービスの定義。ルートの `compose.yaml` から読み込まれるので、コマンドはリポジトリのルートで実行する（`docker compose up -d`） |
| `backend/Dockerfile` | Go のイメージ。開発段階（`dev`: Go のツール + air + golangci-lint + migrate）と本番段階（`runtime`: Cloud Run と同じ distroless）。ビルドの文脈は `backend/` |
| `backend/Dockerfile.dockerignore` | 上のビルドで送らないファイル（`.env` など） |
| `frontend/Dockerfile` | Next.js の開発・workerd（OpenNext の preview）用のイメージ。ソースはマウントするので COPY しない。本番は Workers Builds でビルドするので使わない |
| `db/init.sh` | ローカルの PostgreSQL を初めて起動したときに 1 回だけ実行され、アプリ用の `blog_api` ロールを作る |

## サービス

| サービス | profile | ポート | 内容 |
|--|--|--|--|
| `db` | ― | 5432 | PostgreSQL 18 |
| `api` | ― | 8080 | Go の開発サーバー（air。保存すると再起動） |
| `web` | ― | 3000 | Next.js の開発サーバー |
| `api-prod` | `prod` | 8081 | 本番と同じイメージの Go |
| `web-preview` | `prod` | 8787 | OpenNext でビルドし workerd で動かす Next.js |
| `e2e-seed` | `e2e` | ― | E2E の前に devseed で管理者とサンプル記事を用意する |
| `e2e` | `e2e` | ― | Playwright（`web` と同じネットワークから `localhost:3000` を開く） |

ポートはすべて `127.0.0.1` だけで待ち受けます。コンテナは PC のユーザーと同じ UID・GID で動かします（作ったファイルの持ち主をそろえるため）。

## volume

| 名前 | 中身 |
|--|--|
| `db-data` | DB のデータ（`docker compose down -v` で消える） |
| `go-cache` | Go のモジュール・ビルドのキャッシュ |
| `web-node-modules` | frontend の `node_modules`（PC 側の `frontend/node_modules` は空のまま） |
| `web-cache` | npm・Next.js のキャッシュ |
