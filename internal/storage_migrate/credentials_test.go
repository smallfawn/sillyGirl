package storagemigrate

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"testing"

	"github.com/smallfawn/sillyGirl/core/storage"
	"golang.org/x/crypto/bcrypt"
)

type credentialBucket struct {
	storage.Bucket
	values map[string]string
}

func (bucket credentialBucket) GetString(keys ...interface{}) string {
	return bucket.values[keys[0].(string)]
}

func (bucket credentialBucket) Set2(key, value interface{}) (string, bool, error) {
	bucket.values[key.(string)] = value.(string)
	return "", true, nil
}

func TestMigrateAdminPassword(t *testing.T) {
	app := credentialBucket{values: map[string]string{}}
	const password = "migration-test"
	block, err := aes.NewCipher(historicalKey)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(password + "\x02\x02")
	cipher.NewCBCEncrypter(block, historicalKey[:aes.BlockSize]).CryptBlocks(payload, payload)
	stored := base64.StdEncoding.EncodeToString(payload)
	if _, _, err := app.Set2("password", stored); err != nil {
		t.Fatal(err)
	}
	changed, err := migrateAdminPassword(app, true)
	if err != nil || !changed || app.GetString("password") != stored {
		t.Fatalf("unexpected preview: %v, %v", changed, err)
	}
	changed, err = migrateAdminPassword(app, false)
	if err != nil || !changed {
		t.Fatalf("unexpected migration: %v, %v", changed, err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(app.GetString("password")), []byte(password)); err != nil {
		t.Fatal(err)
	}
	changed, err = migrateAdminPassword(app, false)
	if err != nil || changed {
		t.Fatalf("unexpected repeated migration: %v, %v", changed, err)
	}
}
