package core

import (
	"crypto/aes"
	"crypto/cipher"
	cryptorand "crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/smallfawn/sillyGirl/core/logs"
)

var aesKeyOnce sync.Once
var activeAesKeyBytes []byte

func activeAesKey() []byte {
	aesKeyOnce.Do(func() {
		if stored := sillyGirl.GetString("aes_key"); stored != "" {
			if decoded, err := hex.DecodeString(stored); err == nil && len(decoded) == 32 {
				activeAesKeyBytes = decoded
			} else {
				logs.Error("无效的 AES 实例密钥")
			}
			return
		}
		key := make([]byte, 32)
		if _, err := cryptorand.Read(key); err != nil {
			logs.Error("生成 AES 实例密钥失败：%v", err)
			return
		}
		if _, _, err := sillyGirl.Set("aes_key", hex.EncodeToString(key)); err != nil {
			logs.Error("保存 AES 实例密钥失败：%v", err)
			return
		}
		activeAesKeyBytes = key
	})
	return activeAesKeyBytes
}

func gcmSeal(key, data []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := cryptorand.Read(nonce); err != nil {
		return "", err
	}
	return "v2:" + base64.StdEncoding.EncodeToString(aead.Seal(nonce, nonce, data, nil)), nil
}

func EncryptByAes(data []byte) (string, error) {
	return gcmSeal(activeAesKey(), data)
}

func DecryptByAes(data string) ([]byte, error) {
	encoded, ok := strings.CutPrefix(data, "v2:")
	if !ok {
		return nil, errors.New("unsupported ciphertext format")
	}
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(activeAesKey())
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(payload) < aead.NonceSize() {
		return nil, errors.New("invalid ciphertext length")
	}
	return aead.Open(nil, payload[:aead.NonceSize()], payload[aead.NonceSize():], nil)
}

func halfEct(str string) string {
	return regexp.MustCompile(`/\*hidden\*/([\s\S]+?)/\*neddih\*/`).ReplaceAllStringFunc(str, func(value string) string {
		encrypted, err := EncryptByAes([]byte(value))
		if err != nil {
			logs.Error("加密插件隐藏内容失败：%v", err)
			return ""
		}
		return fmt.Sprintf(`/** Here is hidden scripts %s */`, encrypted)
	})
}

func halfDeEct(str string) string {
	matches := regexp.MustCompile(`/\*\* Here is hidden scripts ([\s\S]+?) \*/`).FindAllStringSubmatch(str, -1)
	for _, match := range matches {
		if decoded, err := DecryptByAes(match[1]); err == nil {
			str = strings.Replace(str, match[0], string(decoded), 1)
		}
	}
	return str
}
