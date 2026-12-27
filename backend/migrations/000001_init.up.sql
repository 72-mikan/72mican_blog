-- 初期マイグレーション（設計/05 §8）
-- マイグレーションはテーブルの所有者ロールで実行する。アプリの実行時は blog_api で接続する。
-- blog_api ロールはマイグレーションとは別に作っておく（ローカルは backend/localdb/init.sh が作る）。

CREATE SCHEMA IF NOT EXISTS app;
SET search_path TO app;

-- updated_at 自動更新用
CREATE OR REPLACE FUNCTION app.set_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE app.admin_users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email         varchar(254) NOT NULL UNIQUE,
  password_hash text         NOT NULL,
  display_name  varchar(50)  NOT NULL,
  totp_secret   text         NOT NULL,
  totp_last_step bigint,
  last_login_at timestamptz,
  created_at    timestamptz  NOT NULL DEFAULT now(),
  updated_at    timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT admin_users_email_lower CHECK (email = lower(email))
);

CREATE TABLE app.admin_sessions (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  admin_user_id uuid         NOT NULL REFERENCES app.admin_users(id) ON DELETE CASCADE,
  token_hash    char(64)     NOT NULL UNIQUE,
  user_agent    varchar(512),
  ip_address    inet,
  expires_at    timestamptz  NOT NULL,
  last_used_at  timestamptz  NOT NULL DEFAULT now(),
  created_at    timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX idx_admin_sessions_expires_at ON app.admin_sessions (expires_at);

CREATE TABLE app.login_attempts (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email        varchar(254) NOT NULL,
  ip_address   inet,
  succeeded    boolean      NOT NULL,
  attempted_at timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX idx_login_attempts_email_time ON app.login_attempts (email, attempted_at DESC);
CREATE INDEX idx_login_attempts_ip_time    ON app.login_attempts (ip_address, attempted_at DESC);

CREATE TABLE app.media (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  uploaded_by       uuid         NOT NULL REFERENCES app.admin_users(id),
  storage_path      varchar(500) NOT NULL UNIQUE,
  original_filename varchar(255) NOT NULL,
  mime_type         varchar(50)  NOT NULL
    CHECK (mime_type IN ('image/jpeg','image/png','image/webp','image/gif')),
  size_bytes        integer      NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 5 * 1024 * 1024),
  width             integer,
  height            integer,
  alt_text          varchar(200) NOT NULL DEFAULT '',
  created_at        timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE app.posts (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  author_id      uuid         NOT NULL REFERENCES app.admin_users(id) ON DELETE RESTRICT,
  slug           varchar(200) NOT NULL UNIQUE
    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
  title          varchar(200) NOT NULL,
  excerpt        varchar(300) NOT NULL DEFAULT '',
  body_markdown  text         NOT NULL DEFAULT ''
    CHECK (char_length(body_markdown) <= 100000),
  body_html      text         NOT NULL DEFAULT '',  -- 保存時に Go が生成（表示用）
  cover_media_id uuid REFERENCES app.media(id) ON DELETE SET NULL,
  status         varchar(20)  NOT NULL DEFAULT 'draft'
    CHECK (status IN ('draft','scheduled','published','private')),
  published_at   timestamptz,
  has_promotion  boolean      NOT NULL DEFAULT false,
  created_at     timestamptz  NOT NULL DEFAULT now(),
  updated_at     timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT posts_published_at_required
    CHECK (status NOT IN ('scheduled','published') OR published_at IS NOT NULL)
);
CREATE INDEX idx_posts_visible ON app.posts (published_at DESC) WHERE status IN ('published','scheduled');
CREATE INDEX idx_posts_scheduled_due ON app.posts (published_at) WHERE status = 'scheduled';
CREATE INDEX idx_posts_status_updated ON app.posts (status, updated_at DESC);

CREATE TABLE app.tags (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name       varchar(50) NOT NULL UNIQUE,
  slug       varchar(50) NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE app.post_tags (
  post_id    uuid        NOT NULL REFERENCES app.posts(id) ON DELETE CASCADE,
  tag_id     uuid        NOT NULL REFERENCES app.tags(id)  ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (post_id, tag_id)
);
CREATE INDEX idx_post_tags_tag_id ON app.post_tags (tag_id);

CREATE TABLE app.contacts (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        varchar(50)  NOT NULL,
  email       varchar(254) NOT NULL,
  category    varchar(20)  NOT NULL CHECK (category IN ('blog','work','ad','other')),
  message     text         NOT NULL CHECK (char_length(message) BETWEEN 10 AND 5000),
  status      varchar(20)  NOT NULL DEFAULT 'new'
    CHECK (status IN ('new','read','replied','archived','spam')),
  spam_reason varchar(30),
  ip_hash     char(64),
  user_agent  varchar(500),
  notified_at timestamptz,
  created_at  timestamptz  NOT NULL DEFAULT now(),
  updated_at  timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX idx_contacts_status_created ON app.contacts (status, created_at DESC);
CREATE INDEX idx_contacts_ip_created     ON app.contacts (ip_hash, created_at DESC);
CREATE INDEX idx_contacts_created        ON app.contacts (created_at);

CREATE TABLE app.contact_blocks (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind              varchar(20)  NOT NULL CHECK (kind IN ('email','domain','ip_hash','keyword')),
  value             varchar(254) NOT NULL,
  note              varchar(200) NOT NULL DEFAULT '',
  source_contact_id uuid REFERENCES app.contacts(id) ON DELETE SET NULL,
  created_at        timestamptz  NOT NULL DEFAULT now(),
  UNIQUE (kind, value)
);

-- updated_at トリガー
CREATE TRIGGER trg_admin_users_updated_at BEFORE UPDATE ON app.admin_users
  FOR EACH ROW EXECUTE FUNCTION app.set_updated_at();
CREATE TRIGGER trg_posts_updated_at BEFORE UPDATE ON app.posts
  FOR EACH ROW EXECUTE FUNCTION app.set_updated_at();
CREATE TRIGGER trg_tags_updated_at BEFORE UPDATE ON app.tags
  FOR EACH ROW EXECUTE FUNCTION app.set_updated_at();
CREATE TRIGGER trg_contacts_updated_at BEFORE UPDATE ON app.contacts
  FOR EACH ROW EXECUTE FUNCTION app.set_updated_at();

-- PUBLIC（全ロール）からの権限を外す
REVOKE ALL ON SCHEMA app FROM PUBLIC;

-- Go 専用の DB ロール（最小権限。マイグレーションはテーブル所有者（Neon のプロジェクト作成時の
-- 所有者ロール。例: neondb_owner）で実行し、アプリの実行時は blog_api で接続する）
-- ※ Neon は REST で DB を公開する機能（Data API）を既定では有効にしないので、RLS は使わない。
--   Data API は有効にしない（非公開の「セキュリティ設計」§6）
-- ※ ロール作成とパスワード設定はマイグレーションとは別に手動で行い、パスワードはリポジトリに含めない
--   CREATE ROLE blog_api LOGIN PASSWORD '...';
GRANT USAGE ON SCHEMA app TO blog_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA app TO blog_api;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA app TO blog_api;
