package auth

import (
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// TOTP の設定（RFC 6238 の一般的な値。認証アプリで使える設定）。
const (
	totpPeriod = 30
	totpDigits = otp.DigitsSix
	totpAlgo   = otp.AlgorithmSHA1
	// totpSkew は時計のずれとして許す前後の時間枠の数
	totpSkew = 1
)

// TOTPKey は新しく作った TOTP の秘密の値。
type TOTPKey struct {
	Secret string // base32
	URL    string // otpauth://（QR コードにする）
}

// GenerateTOTP は新しい TOTP の秘密の値を作る（crypto/rand を使う）。
func GenerateTOTP(issuer, account string) (*TOTPKey, error) {
	k, err := totp.Generate(totp.GenerateOpts{
		Issuer: issuer, AccountName: account,
		Period: totpPeriod, Digits: totpDigits, Algorithm: totpAlgo,
	})
	if err != nil {
		return nil, err
	}
	return &TOTPKey{Secret: k.Secret(), URL: k.URL()}, nil
}

// TOTPStep は時刻の時間枠の番号（UNIX 秒 / 30）。
func TOTPStep(t time.Time) int64 { return t.Unix() / totpPeriod }

// ValidateTOTP はコードが現在と前後の時間枠のどれかで正しいかを確かめ、一致した時間枠を返す。
// 使い回しを防ぐため、呼び出し側は返された時間枠より前（同じ枠を含む）のコードを以後拒否する。
func ValidateTOTP(secret, code string, now time.Time) (step int64, ok bool) {
	if len(code) != int(totpDigits) {
		return 0, false
	}
	current := TOTPStep(now)
	matched, found := int64(0), false
	for d := int64(-totpSkew); d <= totpSkew; d++ {
		s := current + d
		want, err := totp.GenerateCodeCustom(secret, time.Unix(s*totpPeriod, 0), totp.ValidateOpts{
			Period: totpPeriod, Digits: totpDigits, Algorithm: totpAlgo,
		})
		if err != nil {
			return 0, false
		}
		if constantTimeEqual(want, code) && !found {
			matched, found = s, true
		}
	}
	return matched, found
}

// GenerateTOTPCode は指定した時刻のコードを作る（テストと確認用）。
func GenerateTOTPCode(secret string, t time.Time) (string, error) {
	return totp.GenerateCodeCustom(secret, t, totp.ValidateOpts{Period: totpPeriod, Digits: totpDigits, Algorithm: totpAlgo})
}
