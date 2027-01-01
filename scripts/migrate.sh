#!/usr/bin/env bash
# ローカルの DB にマイグレーションを実行する（api コンテナの中の migrate コマンドを使う）。
# 使い方: scripts/migrate.sh up | down 1 | version | force <version> | create <name>
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ $# -eq 0 ]]; then
  echo "使い方: scripts/migrate.sh up | down 1 | version | force <version> | create <name>"; exit 1
fi

if [[ "$1" == "create" ]]; then
  docker compose run --rm -T --no-deps api migrate create -ext sql -dir migrations -seq "${2:?名前を指定してください}"
  exit 0
fi

# MIGRATE_DATABASE_URL はテーブルの所有者ロールの接続文字列（docker/compose.yaml で設定）
docker compose run --rm -T api sh -c 'migrate -path migrations -database "$MIGRATE_DATABASE_URL" "$@"' migrate "$@"
