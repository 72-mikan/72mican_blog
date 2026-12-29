# syntax=docker/dockerfile:1
# backend の Dockerfile（設計/02 §6.1・設計/07 §1）。ビルドの文脈は backend/（docker/compose.yaml で指定）
# 除外するファイルは同じディレクトリの Dockerfile.dockerignore
# - dev   : ローカル開発用。Go のツール + air + golangci-lint + migrate。ソースは compose でマウントする
# - build : 本番用のバイナリを作る（cmd/api だけ。確認用コマンドは入れない）
# - runtime: 本番（Cloud Run）と同じ最小イメージ（distroless / nonroot）
# Go のバージョンは go.mod の go の行とそろえる

ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-trixie AS base
WORKDIR /app

# ---------- 開発用 ----------
FROM base AS dev
COPY --from=golangci/golangci-lint:v2.16.0 /usr/bin/golangci-lint /usr/local/bin/golangci-lint
COPY --from=migrate/migrate:v4.20.1 /usr/local/bin/migrate /usr/local/bin/migrate
RUN GOBIN=/usr/local/bin go install github.com/air-verse/air@v1.68.0
# 開発用のコンテナは PC のユーザーの UID で動かすので、キャッシュの置き場所を誰でも書けるようにしておく
ENV GOPATH=/cache/go GOCACHE=/cache/build GOLANGCI_LINT_CACHE=/cache/lint HOME=/tmp
RUN mkdir -p /cache/go /cache/build /cache/lint && chmod -R 0777 /cache
EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

# ---------- 本番用のビルド ----------
FROM base AS build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---------- 本番 ----------
FROM gcr.io/distroless/static-debian13:nonroot AS runtime
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
