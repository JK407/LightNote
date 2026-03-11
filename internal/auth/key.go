package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"

	"golang.org/x/crypto/scrypt"
)

const (
	scryptN     = 32768
	scryptR     = 8
	scryptP     = 1
	scryptKeyLen = 32
	saltSize    = 16
)

// NewSalt 生成随机 salt（16 字节），返回 hex 字符串便于存储
func NewSalt() (string, error) {
	b := make([]byte, saltSize)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// DeriveKey 从密码和 salt 派生 32 字节密钥（用于笔记加密）
func DeriveKey(password, saltHex string) ([]byte, error) {
	salt, err := hex.DecodeString(saltHex)
	if err != nil || len(salt) != saltSize {
		return nil, err
	}
	return scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, scryptKeyLen)
}

// DataKeyBase64 返回派生密钥的 base64，供前端携带
func DataKeyBase64(password, saltHex string) (string, error) {
	key, err := DeriveKey(password, saltHex)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(key), nil
}
