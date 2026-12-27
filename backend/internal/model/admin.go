package model

import "time"

// AdminCredential はログインの検証に使う管理者の情報。
type AdminCredential struct {
	ID           string
	DisplayName  string
	PasswordHash string
	TOTPSecret   string // 暗号化済み
}

// SessionUser はセッションに紐づくログイン中の管理者。
type SessionUser struct {
	SessionID   string
	AdminID     string
	Email       string
	DisplayName string
	ExpiresAt   time.Time
	LastUsedAt  time.Time
}
