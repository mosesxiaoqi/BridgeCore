package aes_crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"eva-bridge-evm-go/internal/log"
	"io"
	"strings"
)

const Letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func ParseAesEncrypt(encryptPk, enSecretKey string) (string, error) {
	priKey, err := parseAesKey(encryptPk, enSecretKey)
	if err != nil {
		log.Logger.Errorf("parse aes encrypt private key err: %s", err)
		return "", err
	}

	return priKey, nil
}

func parseAesKey(encryptPk, enSecretKey string) (string, error) {
	//解密
	key, err := decodeHex(encryptPk[:len(encryptPk)-24])
	nonce, err := decodeHex(encryptPk[len(encryptPk)-24:])

	decKey, err := decrypt(key, []byte(enSecretKey), nonce)
	if err != nil {
		return "", err
	}

	mixPriKey := string(decKey)

	rand2 := mixPriKey[:32]
	key2, err := decodeHex(mixPriKey[32 : len(mixPriKey)-24])
	nonce2, err := decodeHex(mixPriKey[len(mixPriKey)-24:])

	decKey2, err := decrypt(key2, []byte(rand2), nonce2)
	if err != nil {
		return "", err
	}

	priKey := string(decKey2)

	return priKey, nil
}

func encrypt(key, plaintext []byte) ([]byte, []byte) {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		panic(err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	return ciphertext, nonce
}

func decrypt(ciphertext, key, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

func RandFormString(char uint8) int {
	index := strings.IndexByte(Letters, char)
	if index == -1 {
		return 16
	}
	if index > 30 {
		return index % 30
	}
	return index
}

func RandomString(n int) string {
	bytes := make([]byte, n)
	rand.Read(bytes)
	for i, b := range bytes {
		bytes[i] = Letters[b%byte(len(Letters))]
	}
	return string(bytes)
}

func decodeHex(kstr string) ([]byte, error) {
	ciperStr, err := hex.DecodeString(kstr)
	if err != nil {
		return nil, err
	}

	return ciperStr, nil
}
