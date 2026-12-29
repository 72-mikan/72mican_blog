#!/usr/bin/env bash
# ローカルの PostgreSQL の初期化（docker/compose.yaml の db が、データが空のときに 1 回だけ実行する）。
# 本番（Neon）では blog_api ロールを手動で作る。ここの値はローカル専用。
set -euo pipefail

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
-- アプリが接続するロール（DML のみ。テーブルの作成・削除はできない）
CREATE ROLE blog_api LOGIN PASSWORD '${BLOG_API_PASSWORD}';
-- 開発用の DB で public スキーマにオブジェクトを作らせない
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
SQL
