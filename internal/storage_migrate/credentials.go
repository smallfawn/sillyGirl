package storagemigrate

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/smallfawn/sillyGirl/core/storage"
	"golang.org/x/crypto/bcrypt"
)

var historicalKey = []byte("xoxoslslgrgriiiixoxoslslgrgriiii")

func migrateAdminPassword(app storage.Bucket, dryRun bool) (bool, error) {
	value := strings.TrimSpace(app.GetString("password"))
	if value == "" {
		return false, nil
	}
	if _, err := bcrypt.Cost([]byte(value)); err == nil {
		return false, nil
	}
	currentKey, _ := hex.DecodeString(app.GetString("aes_key"))
	password, encrypted := openHistoricalValue(value, currentKey)
	if !encrypted {
		if strings.HasPrefix(value, "v2:") || strings.HasPrefix(value, "$2") {
			return false, errors.New("无法读取旧管理员密码；请使用旧版重置密码后再迁移")
		}
		password = []byte(value)
	}
	hash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}
	if !dryRun {
		if _, _, err := app.Set2("password", string(hash)); err != nil {
			return false, err
		}
	}
	return true, nil
}

func openHistoricalValue(value string, currentKey []byte) ([]byte, bool) {
	encoded, authenticated := strings.CutPrefix(value, "v2:")
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(payload) == 0 {
		return nil, false
	}
	for _, key := range [][]byte{currentKey, historicalKey} {
		block, err := aes.NewCipher(key)
		if err != nil {
			continue
		}
		if authenticated {
			aead, err := cipher.NewGCM(block)
			if err == nil && len(payload) >= aead.NonceSize() {
				if plain, err := aead.Open(nil, payload[:aead.NonceSize()], payload[aead.NonceSize():], nil); err == nil {
					return plain, true
				}
			}
			continue
		}
		if len(payload)%aes.BlockSize != 0 {
			continue
		}
		decoded := make([]byte, len(payload))
		cipher.NewCBCDecrypter(block, key[:aes.BlockSize]).CryptBlocks(decoded, payload)
		padding := int(decoded[len(decoded)-1])
		if padding == 0 || padding > aes.BlockSize || padding >= len(decoded) {
			continue
		}
		plain := decoded[:len(decoded)-padding]
		if strings.Trim(string(decoded[len(plain):]), string(rune(padding))) == "" && utf8.Valid(plain) && strings.IndexFunc(string(plain), unicode.IsControl) == -1 {
			return plain, true
		}
	}
	return nil, false
}
