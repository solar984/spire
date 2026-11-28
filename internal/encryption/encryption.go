package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"github.com/Akkadius/spire/internal/logger"
	"github.com/Akkadius/spire/internal/spireconfig"
	"golang.org/x/crypto/argon2"
	"io"
	"strings"
)

type PasswordConfig struct {
	time    uint32
	memory  uint32
	threads uint8
	keyLen  uint32
}

type Encrypter struct {
	logger         *logger.AppLogger
	encryptionKey  string
	passwordConfig *PasswordConfig
}

func (e *Encrypter) GetEncryptionKey() string {
	return e.encryptionKey
}

func NewEncrypter(
	logger *logger.AppLogger,
	config spireconfig.Config,
) *Encrypter {
	return &Encrypter{
		logger:        logger,
		encryptionKey: config.EncryptionKey,
		passwordConfig: &PasswordConfig{
			time:    1,
			memory:  64 * 1024,
			threads: 4,
			keyLen:  32,
		},
	}
}

func (e *Encrypter) Encrypt(text string, keyString string) string {
	key, _ := hex.DecodeString(keyString)
	plaintext := []byte(text)

	block, err := aes.NewCipher(key)
	if err != nil {
		e.logger.Error().Err(err).Msg("Failed to create new cipher")
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		e.logger.Error().Err(err).Msg("Failed to create new GCM")
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		e.logger.Error().Err(err).Msg("Failed to read random data")
	}

	ciphertext := aesGCM.Seal(nonce, nonce, plaintext, nil)

	return fmt.Sprintf("%x", ciphertext)
}

func (e *Encrypter) Decrypt(encryptedString string, keyString string) string {
	key, _ := hex.DecodeString(keyString)
	enc, _ := hex.DecodeString(encryptedString)

	//Create a new Cipher Block from the key
	block, err := aes.NewCipher(key)
	if err != nil {
		e.logger.Error().Err(err).Msg("Failed to create new cipher")
	}

	//Create a new GCM
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		e.logger.Error().Err(err).Msg("Failed to create new GCM")
	}

	//Get the nonce size
	nonceSize := aesGCM.NonceSize()

	if len(enc) == 0 {
		e.logger.Error().Msg("Encrypted data is empty")
		return ""
	}

	// validate the nonce size
	if len(enc) < nonceSize {
		e.logger.Error().Msg("Encrypted data is too short")
		return ""
	}

	//Extract the nonce from the encrypted data
	nonce, ciphertext := enc[:nonceSize], enc[nonceSize:]

	//Decrypt the data
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		e.logger.Error().Err(err).Msg("Failed to decrypt data")
	}

	return fmt.Sprintf("%s", plaintext)
}

// ComparePassword is used to compare a user-inputted password to a hash to see
// if the password matches or not.
func (e *Encrypter) ComparePassword(password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")

	c := e.passwordConfig
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &c.memory, &c.time, &c.threads)
	if err != nil {
		return false, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	decodedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}
	c.keyLen = uint32(len(decodedHash))

	comparisonHash := argon2.IDKey([]byte(password), salt, c.time, c.memory, c.threads, c.keyLen)

	return subtle.ConstantTimeCompare(decodedHash, comparisonHash) == 1, nil
}

// GeneratePassword is used to generate a new password hash for storing and
// comparing at a later date.
func (e *Encrypter) GeneratePassword(password string) (string, error) {
	c := e.passwordConfig

	// Get a Salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, c.time, c.memory, c.threads, c.keyLen)

	// Base64 encode the salt and hashed password.
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	format := "$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s"
	full := fmt.Sprintf(format, argon2.Version, c.memory, c.time, c.threads, b64Salt, b64Hash)
	return full, nil
}
