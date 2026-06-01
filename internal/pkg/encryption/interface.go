package encryption

type IEncryptionProvider interface {
	Encrypt(data any, secretKey string) ([]byte, error)
	Decrypt(ciphertext []byte, secretKey string, dest any) error
	GenerateSecretKey() string
}
