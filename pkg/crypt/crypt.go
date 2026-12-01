package crypt

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

func GenToken(length int) (string, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil { return "", err }
	return hex.EncodeToString(bytes), nil
}

func GenHash(msg, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

func CheckHash(msg, hash, secret string) error {
	hash1 := hash
	hash2 := GenHash(msg, secret)
	if hash1 != hash2 { return errors.New("Hash mismatch") }
	return nil
}
