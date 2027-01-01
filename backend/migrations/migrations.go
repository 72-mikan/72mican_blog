// Package migrations はマイグレーションの SQL を埋め込む（テストでスキーマを作るために使う）。
// 本番・ローカルの DB への適用は migrate コマンドで行う（scripts/migrate.sh）。
package migrations

import "embed"

// FS は migrations ディレクトリの SQL ファイル。
//
//go:embed *.sql
var FS embed.FS
