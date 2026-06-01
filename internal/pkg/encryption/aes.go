package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"

	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/str"
)

type AESEncryptionProvider struct {
	encryptionConfig config.EncryptionConfig
}

func (enc *AESEncryptionProvider) GenerateKey(iv, secretKey string) []byte {
	hash := md5.Sum([]byte(iv + secretKey))
	return []byte(hex.EncodeToString(hash[:]))
}

func (enc *AESEncryptionProvider) Encrypt(data any, secretKey string) ([]byte, error) {
	finalKey := enc.GenerateKey(enc.encryptionConfig.DatabaseIVKey, secretKey)
	block, err := aes.NewCipher([]byte(finalKey))
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	dataByte, _ := json.Marshal(data)
	ciphertext := gcm.Seal(nonce, nonce, dataByte, nil)
	output := base64.StdEncoding.EncodeToString(ciphertext)

	return []byte(output), nil
}

func (enc *AESEncryptionProvider) Decrypt(ciphertext []byte, secretKey string, dest any) error {
	finalKey := enc.GenerateKey(enc.encryptionConfig.DatabaseIVKey, secretKey)
	block, err := aes.NewCipher(finalKey)
	if err != nil {
		return err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	dataByte, err := base64.StdEncoding.DecodeString(string(ciphertext))
	if err != nil {
		return err
	}

	nonceSize := gcm.NonceSize()
	nonce, ciphertext := dataByte[:nonceSize], dataByte[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return err
	}

	err = json.Unmarshal(plaintext, &dest)
	if err != nil {
		return err
	}

	return nil
}

func (enc *AESEncryptionProvider) GenerateSecretKey() string {
	return str.RandomString(16)
}

func NewAESEncryptionProvider(config config.Config) IEncryptionProvider {
	return &AESEncryptionProvider{
		encryptionConfig: config.Encryption,
	}
}
