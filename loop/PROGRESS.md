# 進捗の記録

## 要確認（人の判断が必要なこと）

<!-- ループが追記する。人が答えたら、答えを書いて「解決済み」に移す -->

- **PostgreSQL のバージョン**（T01）: Neon のプロジェクトがまだないので、ローカルは最新のメジャー（`postgres:18`）にした。Neon を作るときに同じメジャーを選ぶか、違う場合は `docker-compose.yml` の `db` を合わせる。
- **ループの起動に「信頼済み」の登録が必要**（2026-12-27）: `scripts/loop.sh` で起動した `claude -p` が「このフォルダは信頼されていない」として `.claude/settings.json` の許可リストを無視したため、コマンドを実行できなかった。一度このフォルダで Claude Code を対話モードで起動し、信頼の確認に同意してから `scripts/loop.sh` を使う。

## 解決済み

- （なし）

## 記録

<!-- 新しい記録を一番上に追記する。書式:
### YYYY-MM-DD HH:MM T00 タスク名（[x] 完了 / [~] 途中 / [!] ブロック）
- やったこと:
- 判断したこと:
- 次回への申し送り:
-->

### 2026-12-27 23:20 T01 backend の雛形（[x] 完了）
- やったこと: `go.mod`（Go 1.27）、Gin のサーバー（`/healthz`、存在しないパスは 404 のエラー形式、終了シグナルで正常に止まる）、`internal/config`（環境変数の読み込みと検証）、`log/slog` の JSON ログ（リクエスト ID、クエリ文字列は書かない）、`.env.example`、`backend/Dockerfile`（dev / build / runtime）、`.air.toml`、`.golangci.yml`、`docker-compose.yml`（db・api・api-prod）。
- 確認: `docker compose up -d api` → `localhost:8080/healthz` 200、`docker compose --profile prod up -d api-prod` → `localhost:8081/healthz` 200。本番イメージは約 17MB、中身は `/api` だけ。`scripts/check.sh` がコンテナの中で 5 件すべて通った。
- 判断したこと: 設定は T01 の時点で使うもの（PORT・APP_ENV・DATABASE_URL・API_HMAC_SECRETS・セッションの期限・予約の公開時刻）だけ。ほかの環境変数は使うタスクで足す。HMAC のシークレットは 64 桁 hex で最大 2 つ（現行,旧）を検証する。405 は返さず 404 にする。
- 次回への申し送り: T02（DB とマイグレーション）。開発段階のイメージに `migrate` を足す。

### 2026-12-27 ループの準備
- `CLAUDE.md`、`loop/`、`scripts/check.sh`、`scripts/loop.sh`、`.githooks/pre-commit`、`.claude/settings.json`（ループが確認なしで使ってよいコマンドと禁止するコマンド）を用意した。
- ローカル環境は Docker Compose に統一する（`設計/02` §6.1）。T00（Docker の確認）は完了。
- 次回への申し送り: T01 から始める。最初の T01 で `docker-compose.yml` と `backend/Dockerfile` を作るまでは、Go のチェックはコンテナで動かない（`scripts/check.sh` は `backend/go.mod` と `docker-compose.yml` をそろえて作る前提）。
