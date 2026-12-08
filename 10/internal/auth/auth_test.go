package auth

import (
	"bytes"
	"encoding/hex"
	"testing"
	"time"
)

func TestPBKDF2Vector(t *testing.T) {
	// RFC/known PBKDF2-HMAC-SHA256: rounds=1, salt="salt", password="password".
	want, _ := hex.DecodeString("120fb6cffcf8b32c43e7225256c4f837a86548c92ccc35480805987cb70be17b4")
	if got := derive([]byte("password"), []byte("salt"), 1); !bytes.Equal(got, want) {
		t.Fatalf("PBKDF2 неверен: %x", got)
	}
}

func TestPasswordHash(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("короткий пароль принят")
	}
	hash1, err := HashPassword("secretPass123")
	if err != nil {
		t.Fatal(err)
	}
	hash2, err := HashPassword("secretPass123")
	if err != nil {
		t.Fatal(err)
	}
	if hash1 == hash2 {
		t.Fatal("хэши с разными солями совпали")
	}
	if !VerifyPassword(hash1, "secretPass123") {
		t.Fatal("верный пароль не принят")
	}
	if VerifyPassword(hash1, "wrongPassword") {
		t.Fatal("неверный пароль принят")
	}
	if VerifyPassword("bad", "secretPass123") {
		t.Fatal("поврежденный хэш принят")
	}
}

func TestSessionExpiration(t *testing.T) {
	m := &Manager{sessions: map[string]Session{"expired": {UserID: 1, ExpiresAt: time.Now().Add(-time.Hour)}}}
	if _, ok := m.Check("expired"); ok {
		t.Fatal("просроченный токен принят")
	}
}
