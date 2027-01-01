# 72mican_blog

個人ブログ（管理者1名だけが投稿し、誰でも閲覧できる）。Next.js（BFF）+ Go（Gin）+ PostgreSQL のモノレポ。
**このリポジトリは公開リポジトリ**。秘密の値と、非公開の設計書の内容を入れない。

## 設計書（実装の正）

| 内容 | 場所 |
|--|--|
| 公開の設計書 | `設計/`（まず `設計/README.md`） |
| 非公開の設計書 | `../72mican_blog_doc/blog/設計/`（セキュリティ設計、運用費、商用化対応、お問い合わせ、公開版で省いた内容） |

- 実装は設計書に従う。設計書と違う作りにしたくなったら、勝手に変えずに `loop/PROGRESS.md` の「要確認」に書く。
- 公開の設計書で「非公開の…」と書かれた部分は、非公開の設計書を読んで実装する。**ただし、非公開の設計書の文章・数値・条件をこのリポジトリ（コード・コメント・コミットメッセージ・ドキュメント）に書き写さない。**
  - 攻撃の手がかりになる値（ログイン試行の回数制限、送信回数の上限、迷惑判定の条件など）は、コードに直接書かず**環境変数（または設定）から読む**。`.env.example` にはダミー値を書く。
- ループの作業中は `設計/` を書き換えない（人が判断して直す）。

## 技術スタックと決定事項

- Frontend: Next.js 最新安定版（16 以降、App Router、TypeScript）。デプロイ先は Cloudflare Workers（OpenNext）。設計方針は `設計/08_フロントエンド設計方針.md`
  - `proxy.ts`（`middleware.ts` ではない）。Server Action のキャッシュ更新は `updateTag`、Route Handler は `revalidateTag(tag, { expire: 0 })`。Cache Components（`use cache`）は使わない
  - Workers の無料プラン（圧縮後 3MiB、CPU 10ms）に収める。重い処理（Markdown 変換など）は Go 側。Vercel 専用の機能は使わない
- Backend: Go + Gin。DB は PostgreSQL（本番 Neon、ローカルは Docker）。ライブラリは `設計/07_ディレクトリ構成・開発規約.md` §3
- ディレクトリ構成: `設計/07_ディレクトリ構成・開発規約.md` §1 に従う
- ローカル環境: **Docker Compose に統一**し、Docker 関係のファイルは `docker/` にまとめる（`docker/compose.yaml`・Dockerfile・DB の初期化。ルートの `compose.yaml` は読み込むだけ）。本番と同じものを動かす（`設計/02` §6.1）。Go は本番と同じ Dockerfile、Next.js は本番相当の確認を workerd（`opennextjs-cloudflare preview`）で行う。Go・Node.js のコマンドは PC で直接実行せず、コンテナの中で実行する

## コマンド

| 目的 | コマンド |
|--|--|
| **全チェック（コミット前に必ず通す）** | `scripts/check.sh` |
| 速いチェック（frontend の build を省く） | `FAST=1 scripts/check.sh` |
| コミット前チェックの有効化（クローンごとに 1 回） | `git config core.hooksPath .githooks` |
| 開発環境の起動（db・api・web） | `docker compose up -d`（作成後） |
| 本番相当も起動（開発用の db・api・web に加えて api-prod・web-preview） | `docker compose --profile prod up -d`（作成後） |
| Backend のコマンド | `docker compose run --rm -T api sh -c 'go test ./...'` |
| Frontend のコマンド | `docker compose run --rm -T --no-deps web sh -c 'npm run test'` |
| E2E（Playwright。devseed の管理者でログインする） | `docker compose --profile e2e run --rm e2e` |
| 後片付け | `docker compose down`（DB のデータも消すときは `-v`） |

存在しないディレクトリのチェックは `scripts/check.sh` が飛ばす。新しいチェック（lint など）を足したら `scripts/check.sh` にも足す。

## 規約

- コミットするときは必ずテストを実行する。`.githooks/pre-commit` が `scripts/check.sh`（テストを含む全チェック）を自動で実行し、失敗したらコミットは止まる。失敗したら直してからコミットし直す
- コミット: Conventional Commits（`feat:` `fix:` `test:` `chore:` `docs:`）。メッセージは日本語。1 タスク 1 コミットを基本にする
- ブランチ: `main` に直接コミットしない。作業ブランチ → PR → main
- 型は `type` に統一、Result 型でエラーを返す（`設計/08` §1）
- テスト: HMAC 署名は Go と TypeScript で同じテストベクタ（`backend/testdata/hmac_vectors.json`）を使う
- 秘密の値は `.env` 系ファイル（`backend/.env`・`frontend/.env.local`・`frontend/.dev.vars`）にだけ置く（`.gitignore` 済み）
  - 本番の値は扱わない（作らない・読まない・聞かない）
  - ローカル用の `.env` 系ファイルは、見本（`*.example`）をコピーし、秘密の値には `openssl rand -hex 32` などで作ったローカル専用の値を入れて作ってよい。Git には入れない。値をログ・コミットメッセージ・`loop/PROGRESS.md` に書かない
  - 新しい環境変数を足したら、見本（`*.example`）にもダミー値で足す

## 自律開発ループ

ループは `loop/` のファイルで回す。1 回の実行で 1 タスクだけ進める。

| ファイル | 役割 |
|--|--|
| `loop/PROMPT.md` | 毎回の実行で渡す指示 |
| `loop/TASKS.md` | タスク一覧（順番・完了条件） |
| `loop/PROGRESS.md` | 実行ごとの記録、次回への申し送り、要確認事項 |
| `scripts/loop.sh` | ループを回すスクリプト |

### してはいけないこと

- PR のマージ、`main` への直接コミット・push（作業ブランチへの push と PR の作成までは許可）
- `git push --force`、他のブランチへの push
- デプロイ、外部サービスのアカウント・課金・DNS の操作
- 本番の秘密の値の作成・読み取り、秘密の値（ローカル用も含む）のコミット
- チェックを通すためのテストの削除・無効化、`--no-verify`
- 完了条件を満たしていないタスクに完了の印を付けること
