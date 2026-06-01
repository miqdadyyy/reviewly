package str

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const charset = "abcdefghijklmnopqrstuvwxyz" +
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func StringEllipsis(text string, characterCount int) string {
	if characterCount > len(text) {
		return text
	}
	return fmt.Sprintf("%s...", text[:characterCount])
}

func RandomString(length int) string {
	return RandomStringWithCharset(length, charset)
}

func RandomStringWithCharset(length int, charset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[randomNumber(len(charset))]
	}
	return string(b)
}

func randomNumber(num int) int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(num)))
	if err != nil {
		fmt.Println("error:", err)
		return 0
	}
	return n.Int64()
}
