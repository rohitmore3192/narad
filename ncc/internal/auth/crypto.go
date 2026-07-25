package auth

import (
	"crypto/hmac"
	"crypto/sha1"
)

func hmacSHA1(key, message []byte) []byte {
	mac := hmac.New(sha1.New, key)
	mac.Write(message)
	return mac.Sum(nil)
}
