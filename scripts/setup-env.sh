#!/usr/bin/env bash
# ローカル用の秘密の値のファイルを、見本（*.example）から作る。秘密の値はその場で乱数から作る。
#   backend/.env  frontend/.env.local  frontend/.dev.vars
# すでにあるファイルは上書きしない（作り直すときは消してから実行する）。値は画面に表示しない。
# 使い方: scripts/setup-env.sh
set -euo pipefail
cd "$(dirname "$0")/.."

hex32() { openssl rand -hex 32; }
base32_secret() {
  if command -v python3 >/dev/null 2>&1; then
    python3 -c 'import base64,os;print(base64.b32encode(os.urandom(20)).decode())'
  else
    head -c 20 /dev/urandom | base32 | tr -d '=\n'
  fi
}
password() { openssl rand -base64 24 | tr -d '/+=\n' | cut -c1-24; }

# 見本の KEY=値 の行のうち、指定したキーの値を置き換えて書き出す（値は環境変数で渡す）
render() {
  local src="$1" dst="$2"
  shift 2
  ( umask 077; env "$@" awk '
      BEGIN { FS = "=" }
      /^[A-Z_][A-Z0-9_]*=/ { if ($1 in ENVIRON && ENVIRON[$1] != "" && index(ENVIRON["KEYS"], " " $1 " ")) { print $1 "=" ENVIRON[$1]; next } }
      { print }
    ' "${src}" > "${dst}" )
  echo "作成しました: ${dst}"
}

hmac=$(hex32)
cron=$(hex32)

if [[ -f backend/.env ]]; then
  echo "そのままにします（すでにあります）: backend/.env"
  # frontend の HMAC の値を backend と合わせる
  hmac=$(grep '^API_HMAC_SECRETS=' backend/.env | cut -d= -f2 | cut -d, -f1)
else
  render backend/.env.example backend/.env \
    KEYS=" API_HMAC_SECRETS TOTP_ENCRYPTION_KEY SEED_ADMIN_PASSWORD SEED_ADMIN_TOTP_SECRET " \
    API_HMAC_SECRETS="${hmac}" \
    TOTP_ENCRYPTION_KEY="$(hex32)" \
    SEED_ADMIN_PASSWORD="$(password)" \
    SEED_ADMIN_TOTP_SECRET="$(base32_secret)"
fi

if [[ -f frontend/.env.local ]]; then
  echo "そのままにします（すでにあります）: frontend/.env.local"
  cron=$(grep '^CRON_SECRET=' frontend/.env.local | cut -d= -f2)
else
  render frontend/.env.local.example frontend/.env.local \
    KEYS=" API_HMAC_SECRET CRON_SECRET " API_HMAC_SECRET="${hmac}" CRON_SECRET="${cron}"
fi

if [[ -f frontend/.dev.vars ]]; then
  echo "そのままにします（すでにあります）: frontend/.dev.vars"
else
  render frontend/.dev.vars.example frontend/.dev.vars \
    KEYS=" API_HMAC_SECRET CRON_SECRET " API_HMAC_SECRET="${hmac}" CRON_SECRET="${cron}"
fi
