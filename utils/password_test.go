package utils

import (
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "test-password-123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password {
		t.Error("hash should not equal plaintext")
	}

	if !CheckPassword(hash, password) {
		t.Error("CheckPassword should return true for correct password")
	}

	if CheckPassword(hash, "wrong-password") {
		t.Error("CheckPassword should return false for wrong password")
	}
}

func TestCheckPasswordLegacyMD5(t *testing.T) {
	// Legacy MD5 hash (not bcrypt)
	legacyHash := "e10adc3949ba59abbe56e057f20f883e"

	if !CheckPassword(legacyHash, "e10adc3949ba59abbe56e057f20f883e") {
		t.Error("legacy MD5 should match")
	}
	if CheckPassword(legacyHash, "wrong") {
		t.Error("legacy MD5 should not match wrong password")
	}
}
