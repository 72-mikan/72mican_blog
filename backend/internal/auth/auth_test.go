package auth

import (
	"strings"
	"testing"
	"time"
)

// テストでは計算を軽くする（本番の値は設定で渡す）
var testParams = Argon2Params{MemoryKiB: 8 * 1024, Time: 1, Threads: 1}

func TestPassword(t *testing.T) {
	h, err := HashPassword("correct horse battery staple", testParams)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=8192,t=1,p=1$") {
		t.Errorf("hash format = %s", h)
	}
	if strings.Contains(h, "correct horse") {
		t.Error("hash must not contain the password")
	}
	if ok, err := VerifyPassword("correct horse battery staple", h); err != nil || !ok {
		t.Errorf("verify correct = %v, %v", ok, err)
	}
	if ok, _ := VerifyPassword("wrong password", h); ok {
		t.Error("verify wrong = true")
	}

	h2, _ := HashPassword("correct horse battery staple", testParams)
	if h == h2 {
		t.Error("salt must differ between hashes")
	}
}

func TestVerifyPassword_InvalidHash(t *testing.T) {
	for _, h := range []string{
		"", "plain", "$argon2i$v=19$m=8192,t=1,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=18$m=8192,t=1,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=99999999,t=1,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA", // メモリが大きすぎる
		"$argon2id$v=19$m=8192,t=1,p=1$!!!$aGFzaGhhc2hoYXNoaGFzaA",
	} {
		if ok, err := VerifyPassword("x", h); ok || err == nil {
			t.Errorf("VerifyPassword(%q) = %v, %v; want error", h, ok, err)
		}
	}
}

func TestSecretBox(t *testing.T) {
	key := strings.Repeat("ab", 32)
	box, err := NewSecretBox(key)
	if err != nil {
		t.Fatal(err)
	}
	enc1, _ := box.Encrypt("JBSWY3DPEHPK3PXP")
	enc2, _ := box.Encrypt("JBSWY3DPEHPK3PXP")
	if enc1 == enc2 {
		t.Error("nonce must differ each time")
	}
	if strings.Contains(enc1, "JBSWY3DPEHPK3PXP") || !strings.HasPrefix(enc1, "v1:") {
		t.Errorf("stored value = %s", enc1)
	}
	if got, err := box.Decrypt(enc1); err != nil || got != "JBSWY3DPEHPK3PXP" {
		t.Errorf("decrypt = %q, %v", got, err)
	}

	other, _ := NewSecretBox(strings.Repeat("cd", 32))
	if _, err := other.Decrypt(enc1); err == nil {
		t.Error("decrypt with another key must fail")
	}
	tampered := enc1[:len(enc1)-4] + "AAAA"
	if _, err := box.Decrypt(tampered); err == nil {
		t.Error("decrypt tampered must fail")
	}
	for _, k := range []string{"", "abcd", strings.Repeat("zz", 32)} {
		if _, err := NewSecretBox(k); err == nil {
			t.Errorf("NewSecretBox(%q) must fail", k)
		}
	}
}

func TestTOTP(t *testing.T) {
	k, err := GenerateTOTP("72mican_blog", "admin@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(k.URL, "otpauth://totp/") || len(k.Secret) < 16 {
		t.Errorf("key = %+v", k)
	}

	now := time.Unix(1_800_000_015, 0)
	step := TOTPStep(now)
	code := func(d int64) string {
		c, err := GenerateTOTPCode(k.Secret, time.Unix((step+d)*30, 0))
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	for _, d := range []int64{-1, 0, 1} {
		got, ok := ValidateTOTP(k.Secret, code(d), now)
		if !ok || got != step+d {
			t.Errorf("offset %d: ok=%v step=%d want %d", d, ok, got, step+d)
		}
	}
	for _, d := range []int64{-2, 2} {
		if _, ok := ValidateTOTP(k.Secret, code(d), now); ok {
			t.Errorf("offset %d must be rejected", d)
		}
	}
	for _, c := range []string{"", "12345", "1234567", "abcdef"} {
		if _, ok := ValidateTOTP(k.Secret, c, now); ok {
			t.Errorf("code %q must be rejected", c)
		}
	}
}
