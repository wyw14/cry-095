package auth

import (
	"testing"
	"time"
)

func TestSignerRejectsExpiredAndTamperedTokens(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	signer := NewSigner("local-secret", func() time.Time { return now })
	token, err := signer.Issue("u", []string{"band_member"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = signer.Verify(token + "x"); err == nil {
		t.Fatal("tampered token accepted")
	}
	expired := NewSigner("local-secret", func() time.Time { return now.Add(2 * time.Minute) })
	if _, err = expired.Verify(token); err == nil {
		t.Fatal("expired token accepted")
	}
}
