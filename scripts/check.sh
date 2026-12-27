#!/usr/bin/env bash
# コミット前の全チェック。存在しないディレクトリのチェックは飛ばす。
# 使い方: scripts/check.sh        （全部）
#         FAST=1 scripts/check.sh （frontend の build を省く）
set -uo pipefail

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

# --- backend（Go） ---
if [[ -f backend/go.mod ]]; then
  gofmt_check() {
    local out; out=$(cd backend && gofmt -l .)
    if [[ -n "${out}" ]]; then echo "gofmt が必要なファイル:"; echo "${out}"; return 1; fi
  }
  step "backend: gofmt" gofmt_check
  step "backend: go vet" bash -c 'cd backend && go vet ./...'
  step "backend: go test" bash -c 'cd backend && go test ./...'
  if command -v golangci-lint >/dev/null 2>&1; then
    step "backend: golangci-lint" bash -c 'cd backend && golangci-lint run'
  fi
else
  echo "--- backend/go.mod がないので backend のチェックを飛ばします"
fi

# --- frontend（Next.js） ---
if [[ -f frontend/package.json ]]; then
  if [[ ! -d frontend/node_modules ]]; then
    step "frontend: npm ci" bash -c 'cd frontend && npm ci'
  fi
  for s in format:check lint typecheck test; do
    step "frontend: npm run ${s}" bash -c "cd frontend && npm run ${s}"
  done
  if [[ "${FAST:-0}" != "1" ]]; then
    step "frontend: npm run build" bash -c 'cd frontend && npm run build'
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
