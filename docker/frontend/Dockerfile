# Next.js のコンテナ（設計/02 §6.1）。ソースは COPY せず compose でマウントする（ビルドの文脈はこのディレクトリだけ）。
# Node.js のバージョンは frontend/.node-version と同じにする。
# workerd（opennextjs-cloudflare preview）が動くよう Debian 系のイメージを使う（alpine は使わない）。
ARG NODE_VERSION=26.15.1
FROM node:${NODE_VERSION}-trixie-slim AS dev

# workerd（opennextjs-cloudflare preview）が外部（Turnstile など）に HTTPS で接続するために CA 証明書が要る
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /app
# node_modules・npm のキャッシュは compose の volume に置く。PC のユーザー（UID）で書けるようにしておく
RUN mkdir -p /app/node_modules /cache/npm /cache/next \
 && chmod 0777 /app/node_modules /cache /cache/npm /cache/next
ENV npm_config_cache=/cache/npm \
    NEXT_TELEMETRY_DISABLED=1 \
    HOME=/tmp

EXPOSE 3000
# 依存が入っていなければ入れてから開発サーバーを起動する
CMD ["sh", "-c", "[ -f node_modules/.package-lock.json ] || npm ci; exec npm run dev -- --hostname 0.0.0.0 --port 3000"]
