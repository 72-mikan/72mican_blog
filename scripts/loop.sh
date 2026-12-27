#!/usr/bin/env bash
# 自律開発ループ: Claude Code を 1 回 1 タスクで繰り返し実行する。
# 使い方: scripts/loop.sh [最大回数（既定 5）]
#         LOOP_RESUME=1 scripts/loop.sh  （チェックが通らずに止まった作業の続きから再開）
# 止め方: Ctrl+C、または別のターミナルで `touch loop/STOP`
#
# - main ブランチでは動かない（作業ブランチで実行する）
# - 各回の出力は loop/logs/ に保存する（Git には入れない）
# - 各回の最後に作業ブランチを push し、PR がなければ作る。マージは人がする
# - チェック（テスト）が通らなかった回は <<LOOP_RETRY>> で終わり、次の回が続きから直す。
#   同じ問題で続けて LOOP_MAX_RETRY 回（既定 3）通らなければ、人の確認のため止める
# - デプロイはしない
set -uo pipefail

cd "$(dirname "$0")/.."

max="${1:-5}"
per_run_timeout="${LOOP_TIMEOUT:-45m}"
max_retry="${LOOP_MAX_RETRY:-3}"
retry=0
doc_dir="../72mican_blog_doc"

branch=$(git branch --show-current)
if [[ "${branch}" == "main" || -z "${branch}" ]]; then
  echo "main（または detached HEAD）では実行できません。作業ブランチを作ってください:"
  echo "  git switch -c feature/phase1"
  exit 1
fi
if [[ -n "$(git status --porcelain)" && "${LOOP_RESUME:-0}" != "1" ]]; then
  echo "コミットしていない変更があります。コミットするか退避してから実行してください。"
  echo "チェックが通らずに止まった作業の続きをループに直させるときは: LOOP_RESUME=1 scripts/loop.sh"
  exit 1
fi
if [[ "$(git config core.hooksPath)" != ".githooks" ]]; then
  echo "コミット前チェックが有効になっていません。次を実行してください:"
  echo "  git config core.hooksPath .githooks"
  exit 1
fi
if ! docker info >/dev/null 2>&1; then
  echo "Docker が動いていません。Docker を起動してから実行してください（チェックはコンテナの中で実行します）。"
  exit 1
fi
if ! command -v claude >/dev/null 2>&1; then
  echo "claude コマンドが見つかりません。"; exit 1
fi

add_dir=()
if [[ -d "${doc_dir}" ]]; then
  add_dir=(--add-dir "${doc_dir}")
else
  echo "注意: ${doc_dir} がないため、非公開の設計書を読めません。"
fi

mkdir -p loop/logs
rm -f loop/STOP

git fetch -q origin main
main_sha=$(git rev-parse origin/main)

for ((i = 1; i <= max; i++)); do
  if [[ -f loop/STOP ]]; then
    echo "loop/STOP があるので止めます。"; rm -f loop/STOP; exit 0
  fi

  log="loop/logs/$(date +%Y%m%d-%H%M%S)-${i}.log"
  echo "===== ${i}/${max} 回目（ログ: ${log}） ====="

  timeout "${per_run_timeout}" claude -p "$(cat loop/PROMPT.md)" \
    --permission-mode acceptEdits \
    "${add_dir[@]}" 2>&1 | tee "${log}"
  status=${PIPESTATUS[0]}

  if [[ "$(git branch --show-current)" != "${branch}" ]]; then
    echo "ブランチが変わったので止めます。"; exit 1
  fi
  git fetch -q origin main
  if [[ "$(git rev-parse origin/main)" != "${main_sha}" ]]; then
    echo "origin/main が変わりました（マージまたは main への push）。確認のため止めます。"; exit 1
  fi
  if (( status == 124 )); then
    echo "時間切れ（${per_run_timeout}）で止めます。ログを確認してください。"; exit 1
  fi
  if (( status != 0 )); then
    echo "claude が終了コード ${status} で終わったので止めます。"; exit 1
  fi

  last=$(grep -oE '<<LOOP_(CONTINUE|RETRY|BLOCKED|DONE)>>' "${log}" | tail -1)
  case "${last}" in
    "<<LOOP_CONTINUE>>") retry=0 ;;
    "<<LOOP_RETRY>>")
      retry=$((retry + 1))
      if (( retry >= max_retry )); then
        echo "チェックが ${retry} 回続けて通りませんでした。人の確認のため止めます（変更はコミットせずに残しています。loop/PROGRESS.md を見てください）。"; exit 2
      fi
      echo "チェックが通っていないので、次の回で続きから直します（${retry}/${max_retry}）。"
      continue ;;
    "<<LOOP_DONE>>") echo "すべてのタスクが完了しました。"; exit 0 ;;
    "<<LOOP_BLOCKED>>") echo "人の対応が必要です。loop/PROGRESS.md の「要確認」を見てください。"; exit 2 ;;
    *) echo "終わりの合図が見つからないので止めます。ログを確認してください。"; exit 1 ;;
  esac

  if [[ -n "$(git status --porcelain)" ]]; then
    echo "コミットされていない変更が残っています。確認のため止めます。"; exit 1
  fi
done

echo "最大回数（${max}）に達しました。"
