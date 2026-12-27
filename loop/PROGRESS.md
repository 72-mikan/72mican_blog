# 進捗の記録

## 要確認（人の判断が必要なこと）

<!-- ループが追記する。人が答えたら、答えを書いて「解決済み」に移す -->

- （なし）

## 解決済み

- （なし）

## 記録

<!-- 新しい記録を一番上に追記する。書式:
### YYYY-MM-DD HH:MM T00 タスク名（[x] 完了 / [~] 途中 / [!] ブロック）
- やったこと:
- 判断したこと:
- 次回への申し送り:
-->

### 2026-12-27 ループの準備
- `CLAUDE.md`、`loop/`、`scripts/check.sh`、`scripts/loop.sh`、`.githooks/pre-commit`、`.claude/settings.json`（ループが確認なしで使ってよいコマンドと禁止するコマンド）を用意した。
- ローカル環境は Docker Compose に統一する（`設計/02` §6.1）。T00（Docker の確認）は完了。
- 次回への申し送り: T01 から始める。最初の T01 で `docker-compose.yml` と `backend/Dockerfile` を作るまでは、Go のチェックはコンテナで動かない（`scripts/check.sh` は `backend/go.mod` と `docker-compose.yml` をそろえて作る前提）。
