# 06. API 設計（Go / Gin）

## 1. 共通仕様

| 項目 | 内容 |
|---|---|
| ベース URL | `https://<cloud-run-host>/api/v1`（Next.js のサーバー側環境変数 `API_BASE_URL` にのみ保持） |
| 形式 | JSON（`Content-Type: application/json; charset=utf-8`） |
| 文字コード | UTF-8 |
| 日時 | ISO 8601 / UTC（例: `2026-12-25T10:00:00Z`） |
| 呼び出し元 | **Next.js のサーバー側のみ**。ブラウザからの直接呼び出しは想定しない（CORS ヘッダーは一切返さない） |

### 1.1 共通リクエストヘッダー

| ヘッダー | 必須 | 内容 |
|---|---|---|
| `X-Blog-Timestamp` | ○（`/healthz` 以外） | UNIX 秒。Go のサーバー時刻と ±300 秒以内であること |
| `X-Blog-Signature` | ○（`/healthz` 以外） | HMAC-SHA256 署名（hex）。作り方は非公開の「セキュリティ設計」 |
| `Authorization` | 管理 API のみ | `Bearer <セッショントークン>` |
| `X-Forwarded-Client-IP` | 任意 | 閲覧者/管理者の IP（Next.js が付与。ログ・ログイン試行制限・お問い合わせの送信回数制限用）。署名の対象には含めない（署名を作れるのは秘密鍵を持つ Next.js だけで、通信は HTTPS のため） |
| `X-Request-Id` | 任意 | リクエスト追跡用 UUID |

### 1.2 エラーレスポンス

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "入力内容に誤りがあります",
    "details": [
      { "field": "slug", "message": "既に使用されています" }
    ]
  }
}
```

| HTTP | code | 説明 |
|---|---|---|
| 400 | `VALIDATION_ERROR` | 入力値不正 |
| 401 | `INVALID_SIGNATURE` | HMAC 署名なし・不正・期限切れ（詳細な理由は返さない） |
| 401 | `UNAUTHENTICATED` | セッションなし・期限切れ |
| 401 | `INVALID_CREDENTIALS` | ログイン失敗（メール・パスワード・認証コードのどれが違うかは返さない） |
| 404 | `NOT_FOUND` | 対象なし（非公開記事も 404 として扱う） |
| 409 | `CONFLICT` | スラッグ重複、楽観ロック失敗 |
| 413 | `PAYLOAD_TOO_LARGE` | リクエストボディが 1MB 超 |
| 429 | `TOO_MANY_REQUESTS` | ログイン試行制限など |
| 500 | `INTERNAL_ERROR` | サーバーエラー（内部情報は返さない） |

### 1.3 ページネーション

- クエリ: `page`（1 始まり、デフォルト 1）、`per_page`（デフォルト 10、最大 50）
- レスポンスに `meta` を含める:

```json
"meta": { "page": 1, "per_page": 10, "total": 42, "total_pages": 5 }
```

## 2. API 一覧

### 2.1 ヘルスチェック

| メソッド | パス | 署名 | 認証 | 説明 |
|---|---|---|---|---|
| GET | `/healthz` | 不要 | 不要 | Cloud Run のヘルスチェック用。`{"status":"ok"}` のみ返す |
| GET | `/api/v1/healthz/db` | 必要 | 不要 | DB に `SELECT 1` を流す。**手動の確認用**（死活監視や定期実行には使わない。DB を起こし続けてしまうため。[08 §3.4](./08_フロントエンド設計方針.md#34-db-を不要に起こさないための工夫)） |

### 2.2 公開 API（署名必須・ログイン不要）

| ID | メソッド | パス | 説明 |
|---|---|---|---|
| API-P01 | GET | `/api/v1/posts` | 公開記事一覧。クエリ: `page`, `per_page`, `tag`（タグスラッグ） |
| API-P02 | GET | `/api/v1/posts/:slug` | 公開記事詳細 |
| API-P03 | GET | `/api/v1/tags` | タグ一覧（公開記事数つき） |
| API-P04 | GET | `/api/v1/search` | 記事検索。クエリ: `q`, `page`（Phase 3） |
| API-P05 | GET | `/api/v1/feed` | 全公開記事の slug 一覧（slug, title, published_at, updated_at）。**Phase 1 から**、存在しない記事の URL を Go を呼ばずに 404 にするための確認に使う（[08 §3.4](./08_フロントエンド設計方針.md#34-db-を不要に起こさないための工夫)）。Phase 2 で RSS・サイトマップにも使う |
| API-P06 | POST | `/api/v1/contact` | お問い合わせの送信（Phase 2）。迷惑の判定・保存・管理者へのメール通知（非公開の「お問い合わせ」） |

### 2.3 認証 API（署名必須）

| ID | メソッド | パス | 認証 | 説明 |
|---|---|---|---|---|
| API-A01 | POST | `/api/v1/admin/auth/login` | 不要 | ログイン。セッショントークンを返す |
| API-A02 | POST | `/api/v1/admin/auth/logout` | 必要 | セッション削除 |
| API-A03 | GET | `/api/v1/admin/auth/me` | 必要 | ログイン中の管理者情報 |

### 2.3.1 内部ジョブ API（署名必須・ログイン不要）

| ID | メソッド | パス | 説明 |
|---|---|---|---|
| API-J01 | POST | `/api/v1/internal/scheduled-posts/publish` | 公開日時を過ぎた予約中の記事を `published` にし、変更した記事の `slug` 一覧を返す。Next.js の定期ジョブ用 Route Handler からのみ呼ばれる（[§3 API-J01](#api-j01-予約公開ジョブ-post-apiv1internalscheduled-postspublish)） |
| API-J02 | POST | `/api/v1/internal/maintenance/daily` | 毎日の保守処理: 保存期間を過ぎた問い合わせの削除、通知に失敗した問い合わせの再送（Phase 2）。Next.js の `/api/cron/daily` からのみ呼ばれる（API-J01 の後に呼ぶ） |

### 2.4 管理 API（署名必須・ログイン必須）

| ID | メソッド | パス | 説明 |
|---|---|---|---|
| API-M01 | GET | `/api/v1/admin/posts` | 全記事一覧。クエリ: `status`(`draft`/`scheduled`/`published`/`private`、省略で全件), `page`, `per_page` |
| API-M02 | GET | `/api/v1/admin/posts/:id` | 記事取得（全ステータス。プレビュー画面でも使用） |
| API-M03 | POST | `/api/v1/admin/posts` | 記事作成 |
| API-M04 | PUT | `/api/v1/admin/posts/:id` | 記事更新（楽観ロック） |
| API-M05 | DELETE | `/api/v1/admin/posts/:id` | 記事削除 |
| API-M14 | PATCH | `/api/v1/admin/posts/:id/status` | ステータスのみ変更（一覧画面からの公開・非公開の切替、予約の取り消し） |
| API-M15 | POST | `/api/v1/admin/markdown/render` | 未保存の Markdown を HTML に変換して返す（編集画面のプレビュー用。Phase 2）。保存時と同じ変換処理を使う |
| API-M16 | GET | `/api/v1/admin/contacts` | お問い合わせ一覧。クエリ: `box`（`inbox` = new・read・replied / `spam` / `archived`）, `page`。レスポンスに未読数（`unread_count`）を含める |
| API-M17 | GET | `/api/v1/admin/contacts/:id` | お問い合わせ詳細。`new` なら `read` に更新して返す |
| API-M18 | PATCH | `/api/v1/admin/contacts/:id` | ステータス変更（`read` / `replied` / `archived` / `spam` / 迷惑ではない = `read`）。`spam` にするときは `block: { email: bool, domain: bool, ip: bool }` でブロックリストにも登録できる |
| API-M19 | DELETE | `/api/v1/admin/contacts/:id` | お問い合わせ削除 |
| API-M20 | GET | `/api/v1/admin/contact-blocks` | ブロックリスト一覧（`ip_hash` の値は返さず「送信元（IP）」とだけ表示） |
| API-M21 | POST | `/api/v1/admin/contact-blocks` | ブロック対象の手動追加（`email` / `domain` / `keyword`） |
| API-M22 | DELETE | `/api/v1/admin/contact-blocks/:id` | ブロック対象の削除 |
| API-M06 | GET | `/api/v1/admin/tags` | タグ一覧 |
| API-M07 | POST | `/api/v1/admin/tags` | タグ作成 |
| API-M08 | PUT | `/api/v1/admin/tags/:id` | タグ更新 |
| API-M09 | DELETE | `/api/v1/admin/tags/:id` | タグ削除 |
| API-M10 | POST | `/api/v1/admin/media/upload-url` | 画像アップロード用の署名付き URL 発行（Phase 2） |
| API-M11 | POST | `/api/v1/admin/media` | アップロード完了後のメタ情報登録（Phase 2） |
| API-M12 | GET | `/api/v1/admin/media` | 画像一覧（Phase 2） |
| API-M13 | DELETE | `/api/v1/admin/media/:id` | 画像削除（R2 からも削除）（Phase 2） |

## 3. API 詳細

### API-P01 公開記事一覧 `GET /api/v1/posts?page=1&tag=go`

**レスポンス 200**

```json
{
  "data": [
    {
      "id": "6f1c...",
      "slug": "hello-world",
      "title": "はじめての投稿",
      "excerpt": "ブログを始めました。",
      "cover_image_url": "https://media.example.com/posts/2026/12/abc.webp",
      "published_at": "2026-12-25T01:00:00Z",
      "has_promotion": false,
      "tags": [{ "name": "Go", "slug": "go" }]
    }
  ],
  "meta": { "page": 1, "per_page": 10, "total": 1, "total_pages": 1 }
}
```

### API-P02 公開記事詳細 `GET /api/v1/posts/:slug`

**レスポンス 200**

```json
{
  "data": {
    "id": "6f1c...",
    "slug": "hello-world",
    "title": "はじめての投稿",
    "excerpt": "ブログを始めました。",
    "body_html": "<h2 id=\"hajimeni\">はじめに</h2>\n<p>...</p>",
    "cover_image_url": null,
    "published_at": "2026-12-25T01:00:00Z",
    "has_promotion": false,
    "updated_at": "2026-12-25T02:00:00Z",
    "author": { "display_name": "mican" },
    "tags": [{ "name": "Go", "slug": "go" }]
  }
}
```

- 公開中でない記事（下書き・非公開・公開日時前の予約中）は **404**（存在を推測されないよう、すべて同じ応答にする）。
- 本文は `body_html`（保存時に変換・サニタイズ済みの HTML）だけを返し、`body_markdown` は返さない。Next.js はこれをそのまま表示する（Markdown の変換ライブラリを Next.js に入れないため。[04 §3](./04_ER図.md#3-設計方針)）。管理 API（API-M02）は `body_markdown` と `body_html` の両方を返す。

### API-A01 ログイン `POST /api/v1/admin/auth/login`

**リクエスト**

```json
{
  "email": "me@example.com",
  "password": "********",
  "totp_code": "123456",
  "turnstile_token": "0.xxxx"
}
```

**処理**

1. Turnstile トークンを Cloudflare の siteverify API で検証
2. `login_attempts` を確認し、同じメールアドレスまたは同じ IP の失敗が一定回数を超えていれば 429（しきい値は非公開）
3. メールで `admin_users` を検索。存在しなくてもダミーハッシュで argon2id 検証を行い、処理時間を揃える（ユーザー存在の推測防止）
4. パスワードが正しければ `totp_code` を検証する（非公開の「セキュリティ設計」§5.3）。正しければ `totp_last_step` を更新し、更新できなければ（使用済みのコード）失敗とする
5. 成否を `login_attempts` に記録。パスワードとコードのどちらの誤りも同じ 1 回の失敗として数え、応答はどちらも 401 `INVALID_CREDENTIALS` にする（どちらが違うかは返さない。サーバーのログにだけ残す）
6. 成功時: 32 バイトの暗号学的乱数でトークン生成 → SHA-256 を `admin_sessions` に保存 → 生トークンを返す

**レスポンス 200**

```json
{
  "data": {
    "session_token": "base64url-43chars...",
    "expires_at": "2027-01-01T10:00:00Z",
    "user": { "id": "…", "display_name": "mican" }
  }
}
```

- Next.js はこのトークンを `__Host-session` Cookie（HttpOnly / Secure / SameSite=Lax / Path=/）に保存し、**ブラウザの JS からは読めない**ようにする。

### API-M03 記事作成 `POST /api/v1/admin/posts`

**リクエスト**

```json
{
  "title": "はじめての投稿",
  "slug": "hello-world",
  "excerpt": "",
  "body_markdown": "# はじめに\n...",
  "cover_media_id": null,
  "status": "scheduled",
  "published_at": null,
  "scheduled_date": "2027-01-01",
  "has_promotion": false,
  "tag_ids": ["a1b2...", "c3d4..."]
}
```

**バリデーション**

| 項目 | ルール |
|---|---|
| title | 必須、1〜200 文字 |
| slug | 必須、`^[a-z0-9]+(-[a-z0-9]+)*$`、200 文字以内、一意（重複時 409） |
| excerpt | 300 文字以内。空なら本文先頭 120 文字から Markdown 記号を除去して生成 |
| body_markdown | 100,000 文字以内 |
| status | `draft` / `scheduled` / `published` / `private`（作成時は `private` 不可） |
| published_at | `published` / `private` で使う。`published` で未指定なら現在時刻を設定。`scheduled` では使わない（`scheduled_date` から計算する）。`draft` で指定された値は保存するが公開には使わない |
| scheduled_date | `scheduled` のとき必須（`YYYY-MM-DD`、JST の日付）。Go が「その日の `SCHEDULED_PUBLISH_TIME`（既定 07:00 JST）」を UTC にして `published_at` に保存する。その日時が現在より前なら 400（例: 7:00 を過ぎてから当日を指定） |
| has_promotion | boolean（省略時 false） |
| tag_ids | 存在するタグ ID のみ、最大 10 個 |

**レスポンス 201**: 作成した記事（API-M02 と同じ形式）

- 保存前に Go が `body_markdown` を HTML に変換して `body_html` に入れる（API-M04 も同じ）。処理は次の順で、`internal/markdown` にまとめる。
  1. goldmark（GFM 拡張）で HTML に変換する。生の HTML タグは出力しない
  2. 見出しに `id` を付ける（目次・アンカーリンク用）
  3. コードブロックを chroma で色付けする（色は `class` で出力し、CSS は Next.js 側に置く）
  4. 外部リンクに `rel="noopener noreferrer"`、アフィリエイト用のドメイン（設定で管理）へのリンクに `rel="sponsored noopener"` を付ける
  5. bluemonday で許可したタグ・属性以外を取り除く（XSS 対策。非公開の「セキュリティ設計」§8）
- 記事の INSERT と `post_tags` の INSERT は **1 トランザクション** で行う。
- レスポンスには `is_visible`（現在公開側に表示されているか）を含め、Next.js がキャッシュ更新の要否を判断できるようにする。

### API-M04 記事更新 `PUT /api/v1/admin/posts/:id`

- リクエストは API-M03 と同じ項目 + `"updated_at": "2026-12-25T02:00:00Z"`（編集開始時に取得した値）
- DB の `updated_at` と一致しなければ **409 CONFLICT**（別タブなどで更新済み）
- `post_tags` は「全削除 → 再登録」で置き換え（同一トランザクション）

### API-M15 Markdown のプレビュー変換 `POST /api/v1/admin/markdown/render`（Phase 2）

**リクエスト**: `{ "markdown": "# はじめに\n..." }`（100,000 文字以内）

**レスポンス 200**: `{ "data": { "html": "<h2 id=\"hajimeni\">はじめに</h2>..." } }`

- 保存時（API-M03 / M04）と**同じ変換処理**を使うため、プレビューと公開ページの見た目が一致する。
- DB には書き込まない。編集画面から入力が止まって 500ms ほど後に呼ぶ（Server Action 経由）。

### API-M14 ステータス変更 `PATCH /api/v1/admin/posts/:id/status`

**リクエスト**

```json
{ "status": "private", "published_at": null, "scheduled_date": null, "updated_at": "2026-12-25T02:00:00Z" }
```

| 遷移 | ルール |
|---|---|
| → `published` | `published_at` が空なら、記事に保存済みの公開日時を使い、それも無ければ現在時刻（非公開からの再公開では元の日時を引き継ぐ） |
| → `scheduled` | `scheduled_date` 必須（API-M03 と同じルール。公開日時は予約日の公開時刻になる） |
| → `private` / `draft` | `published_at` は変更しない |
| 共通 | `updated_at` による楽観ロック（不一致は 409）。遷移は [01 §3.3 の状態遷移図](./01_要件定義.md#33-記事の公開状態ステータス) に無いもの（例: `draft` → `private`）は 400 |

**レスポンス 200**: `{ "data": { "id": "…", "slug": "…", "status": "private", "published_at": "…", "is_visible": false, "was_visible": true, "updated_at": "…" } }`

- `was_visible` / `is_visible`（変更前後に公開側に表示されていたか）を返し、Next.js はどちらかが `true` ならキャッシュを再検証する。

### API-J01 予約公開ジョブ `POST /api/v1/internal/scheduled-posts/publish`

**処理**: `UPDATE posts SET status='published' WHERE status='scheduled' AND published_at <= now() RETURNING slug`（[05 §9](./05_テーブル定義書.md#9-主要クエリ例)）

**レスポンス 200**

```json
{ "data": { "published": [{ "id": "…", "slug": "new-year-2027" }] } }
```

- 対象が無ければ空配列。何度呼んでも結果が同じになる（冪等）。
- 呼び出し元は Next.js の Route Handler `POST /api/cron/daily`（毎日 7:00 JST）のみ（HMAC 署名で確認）。呼び出しの流れは [02 §2.3](./02_システム構成・デプロイ.md#23-予約公開の流れ) を参照。

### API-P06 お問い合わせ送信 `POST /api/v1/contact`（Phase 2）

**リクエスト**（`X-Forwarded-Client-IP` ヘッダーに送信者の IP。署名の対象）

```json
{
  "name": "山田 太郎",
  "email": "taro@example.com",
  "category": "work",
  "message": "記事を拝見し、ご相談がありご連絡しました。…",
  "turnstile_token": "0.xxxx",
  "user_agent": "Mozilla/5.0 ..."
}
```

**処理**（詳細は非公開の「お問い合わせ」§2）

1. 入力チェック（name・email に改行を含む場合も 400）
2. Turnstile を検証（失敗は 400）
3. IP をハッシュ化し、送信回数を確認（上限を超えたら 429。しきい値は非公開）
4. 迷惑な問い合わせかどうかを判定（条件は非公開）→ 該当すれば `status = 'spam'` と `spam_reason` を付けて保存
5. 該当しなければ `status = 'new'` で保存し、Resend で管理者に通知メールを送る（1 日の通知数に上限あり）。成功したら `notified_at` を記録。送信に失敗しても 202 を返す（J02 で再送）

**レスポンス 202**: `{ "data": { "accepted": true } }`


### API-J02 毎日の保守処理 `POST /api/v1/internal/maintenance/daily`（Phase 2）

**処理**

1. `status = 'spam'` かつ 30 日を過ぎた問い合わせを削除
2. 1 年を過ぎた問い合わせを削除
3. `status = 'new'` かつ `notified_at IS NULL` の問い合わせの通知を再送する（最大 20 件）

**レスポンス 200**: `{ "data": { "deleted": 12, "renotified": 0 } }`

- 何度呼んでも問題ない（冪等）。キャッシュの再検証は不要（公開ページに影響しない）。

### API-M10 画像アップロード URL 発行 `POST /api/v1/admin/media/upload-url`

**リクエスト**

```json
{ "filename": "photo.jpg", "mime_type": "image/jpeg", "size_bytes": 345678 }
```

**処理**: MIME・サイズを検証 → 保存パスをサーバー側で生成（`posts/2026/12/{uuid}.jpg`）→ Cloudflare R2 の署名付きアップロード URL（S3 互換 API の PUT。有効期限 5 分）を発行。署名には `Content-Type`、`Content-Length`（申告されたサイズ）、`Cache-Control: public, max-age=31536000, immutable` を含め、申告と違うファイルはアップロードできないようにする

**レスポンス 200**

```json
{ "data": { "upload_url": "https://<account_id>.r2.cloudflarestorage.com/blog-media/posts/2026/12/{uuid}.jpg?X-Amz-...", "storage_path": "posts/2026/12/{uuid}.jpg", "headers": { "Content-Type": "image/jpeg", "Cache-Control": "public, max-age=31536000, immutable" } } }
```

ブラウザがアップロード完了後、Next.js 経由で API-M11 にメタ情報を登録する。登録時に Go は R2 上の実ファイルのサイズ・Content-Type を `HeadObject` で再確認する。画像の公開 URL は `MEDIA_PUBLIC_BASE_URL` + `storage_path`（例: `https://media.example.com/posts/2026/12/{uuid}.jpg`）。

## 4. Gin のルーティング構成（イメージ）

```go
r := gin.New()
r.Use(middleware.RequestID(), middleware.Logger(), gin.Recovery(),
      middleware.BodyLimit(1 << 20), middleware.SecurityHeaders())

r.GET("/healthz", handler.Healthz)

v1 := r.Group("/api/v1", middleware.VerifyHMAC(cfg.HMACSecrets)) // ← すべて署名必須
{
    v1.GET("/healthz/db", handler.HealthzDB)
    v1.GET("/posts", postH.ListPublic)
    v1.GET("/posts/:slug", postH.GetPublic)
    v1.GET("/tags", tagH.ListPublic)

    v1.POST("/admin/auth/login", authH.Login)
    v1.POST("/internal/scheduled-posts/publish", postH.PublishDueScheduled)
    v1.POST("/internal/maintenance/daily", maintH.Daily)
    v1.POST("/contact", middleware.BodyLimit(16<<10), contactH.Submit)

    admin := v1.Group("/admin", middleware.RequireSession(sessionSvc))
    {
        admin.POST("/auth/logout", authH.Logout)
        admin.GET("/auth/me", authH.Me)

        admin.GET("/posts", postH.ListAdmin)
        admin.GET("/posts/:id", postH.GetAdmin)
        admin.POST("/posts", postH.Create)
        admin.PUT("/posts/:id", postH.Update)
        admin.DELETE("/posts/:id", postH.Delete)
        admin.PATCH("/posts/:id/status", postH.ChangeStatus)
        admin.POST("/markdown/render", postH.RenderMarkdown)

        admin.GET("/contacts", contactH.ListAdmin)
        admin.GET("/contacts/:id", contactH.GetAdmin)
        admin.PATCH("/contacts/:id", contactH.Update)
        admin.DELETE("/contacts/:id", contactH.Delete)
        admin.GET("/contact-blocks", contactH.ListBlocks)
        admin.POST("/contact-blocks", contactH.CreateBlock)
        admin.DELETE("/contact-blocks/:id", contactH.DeleteBlock)

        admin.GET("/tags", tagH.ListAdmin)
        admin.POST("/tags", tagH.Create)
        admin.PUT("/tags/:id", tagH.Update)
        admin.DELETE("/tags/:id", tagH.Delete)

        admin.POST("/media/upload-url", mediaH.IssueUploadURL)
        admin.POST("/media", mediaH.Register)
        admin.GET("/media", mediaH.List)
        admin.DELETE("/media/:id", mediaH.Delete)
    }
}
r.NoRoute(func(c *gin.Context) { c.JSON(404, notFound) })
```
