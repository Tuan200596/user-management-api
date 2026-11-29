package utils

import (
	"bytes"
	"encoding/base64"
	"testing"
)

var testAESKey = bytes.Repeat([]byte{1}, 32)

func TestAESRoundTrip(t *testing.T) {
	original := []byte("authentication test payload")

	encrypted, err := EncryptAES(
		original,
		testAESKey,
	)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	decrypted, err := DecryptAES(
		encrypted,
		testAESKey,
	)
	if err != nil {
		t.Fatalf("decryption failed: %v", err)
	}

	if !bytes.Equal(original, decrypted) {
		t.Fatal("decrypted payload does not match")
	}
}

func TestAESInvalidBase64(t *testing.T) {
	_, err := DecryptAES(
		"invalid-base64!",
		testAESKey,
	)

	if err == nil {
		t.Fatal("expected invalid Base64 error")
	}
}

func TestAESShortCiphertext(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"empty", 0},
		{"one_byte", 1},
		{"short_nonce", 5},
		{"missing_tag", 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := base64.URLEncoding.EncodeToString(
				make([]byte, tt.size),
			)

			_, err := DecryptAES(
				input,
				testAESKey,
			)

			if err == nil {
				t.Fatal("expected invalid ciphertext error")
			}
		})
	}
}

func TestAESWrongKey(t *testing.T) {
	encrypted, err := EncryptAES(
		[]byte("test payload"),
		testAESKey,
	)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	wrongKey := bytes.Repeat([]byte{2}, 32)

	_, err = DecryptAES(encrypted, wrongKey)

	if err == nil {
		t.Fatal("expected authentication error")
	}
}

func TestAESTamperedCiphertext(t *testing.T) {
	encrypted, err := EncryptAES(
		[]byte("test payload"),
		testAESKey,
	)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	raw, err := base64.URLEncoding.DecodeString(encrypted)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	raw[len(raw)-1] ^= 1

	tampered := base64.URLEncoding.EncodeToString(raw)

	_, err = DecryptAES(tampered, testAESKey)

	if err == nil {
		t.Fatal("expected ciphertext authentication error")
	}
}

func TestAESRandomNonce(t *testing.T) {
	payload := []byte("same payload")

	first, err := EncryptAES(payload, testAESKey)
	if err != nil {
		t.Fatalf("first encryption failed: %v", err)
	}

	second, err := EncryptAES(payload, testAESKey)
	if err != nil {
		t.Fatalf("second encryption failed: %v", err)
	}

	if first == second {
		t.Fatal("expected different ciphertext")
	}
}

func TestAESInvalidKey(t *testing.T) {
	_, err := EncryptAES(
		[]byte("test payload"),
		[]byte("short-key"),
	)

	if err == nil {
		t.Fatal("expected invalid AES key error")
	}
}
