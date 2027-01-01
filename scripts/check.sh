#!/usr/bin/env bash
# コミット前の全チェック（テストを含む）。Go・Next.js のチェックは Docker のコンテナの中で実行する。
# 存在しないディレクトリのチェックは飛ばす。
# 使い方: scripts/check.sh        （全部）
#         FAST=1 scripts/check.sh （frontend の build を省く）
#         CHECK_ONLY=backend scripts/check.sh （backend だけ。frontend も同じ。CI で使う）
set -uo pipefail

# コンテナは PC のユーザーと同じ UID・GID で動かす（docker/compose.yaml の user。作るファイルの持ち主をそろえる）
export UID
export GID="${GID:-$(id -g)}"
only="${CHECK_ONLY:-}"

cd "$(dirname "$0")/.."

failed=()
ran=0

step() {
  local name="$1"; shift
  ran=$((ran + 1))
  echo "==> ${name}"
  if ! "$@"; then
    failed+=("${name}")
  fi
}

# --- 秘密の値が Git に入っていないか ---
check_no_secrets() {
  local bad
  bad=$(git ls-files | grep -E '(^|/)(\.env(\..*)?|\.dev\.vars(\..*)?|\.envrc)$' | grep -vE '\.example$' || true)
  if [[ -n "${bad}" ]]; then
    echo "Git に入れてはいけないファイルがあります:"; echo "${bad}"; return 1
  fi
}
step "秘密の値のファイルが Git に入っていない" check_no_secrets

# チェックはコンテナの中で実行する（設計/02 §6.1。PC に Go・Node.js は不要）
compose_ok() {
  if [[ ! -f compose.yaml || ! -f docker/compose.yaml ]]; then
    echo "compose.yaml・docker/compose.yaml がありません。チェックはコンテナの中で実行する方針です（設計/02 §6.1）。"; return 1
  fi
}
# api / web コンテナの中でコマンドを実行する（作業ディレクトリはそれぞれ backend / frontend のソース）
in_api() { docker compose --progress quiet run --rm -T api sh -c "$1"; }
in_web() { docker compose --progress quiet run --rm -T --no-deps web sh -c "$1"; }

# --- backend（Go） ---
if [[ "${only}" == "frontend" ]]; then
  echo "--- CHECK_ONLY=frontend なので backend のチェックを飛ばします"
elif [[ -f backend/go.mod ]]; then
  if compose_ok; then
    step "backend: gofmt" in_api 'out=$(gofmt -l .); if [ -n "$out" ]; then echo "gofmt が必要なファイル:"; echo "$out"; exit 1; fi'
    step "backend: go vet" in_api 'go vet ./...'
    step "backend: go test" in_api 'go test ./...'
    step "backend: golangci-lint" in_api 'if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "golangci-lint がイメージにないので飛ばします"; fi'
  else
    failed+=("compose.yaml がない"); ran=$((ran + 1))
  fi
else
  echo "--- backend/go.mod がないので backend のチェックを飛ばします"
fi

# --- frontend（Next.js） ---
if [[ "${only}" == "backend" ]]; then
  echo "--- CHECK_ONLY=backend なので frontend のチェックを飛ばします"
elif [[ -f frontend/package.json ]]; then
  if compose_ok; then
    # node_modules は volume にあるので、package-lock.json が更新されたら入れ直す
    step "frontend: npm ci（package-lock.json が更新されたときだけ）" in_web '[ node_modules/.package-lock.json -nt package-lock.json ] || npm ci'
    for s in format:check lint typecheck test; do
      step "frontend: npm run ${s}" in_web "npm run ${s}"
    done
    if [[ "${FAST:-0}" != "1" ]]; then
      step "frontend: npm run build" in_web 'npm run build'
    fi
  else
    failed+=("compose.yaml がない"); ran=$((ran + 1))
  fi
else
  echo "--- frontend/package.json がないので frontend のチェックを飛ばします"
fi

echo
if (( ${#failed[@]} > 0 )); then
  echo "失敗したチェック（${#failed[@]}/${ran}）:"
  printf '  - %s\n' "${failed[@]}"
  exit 1
fi
echo "すべてのチェックが通りました（${ran} 件）"
