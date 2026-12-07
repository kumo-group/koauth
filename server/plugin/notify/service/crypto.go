package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"strings"

	"github.com/kumo-group/koauth/core/global"
)

const secretPrefix = "enc:v1:"

// secretKey 从 JWT 签名密钥派生 AES-256 密钥。签名密钥本就是部署级机密，
// 不再额外引入一份需要单独管理的密钥。
func secretKey() []byte {
	sum := sha256.Sum256([]byte("notify-channel-secret:" + global.KMA_CONFIG.JWT.SigningKey))
	return sum[:]
}

// encryptSecret 加密通道密钥。空串保持空串，便于表达"未配置"。
func encryptSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if strings.HasPrefix(plain, secretPrefix) {
		return plain, nil
	}
	block, err := aes.NewCipher(secretKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return secretPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// decryptSecret 解密通道密钥。没有前缀的按明文历史数据处理，保证平滑升级。
func decryptSecret(stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	if !strings.HasPrefix(stored, secretPrefix) {
		return stored, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, secretPrefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(secretKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("通道密钥密文损坏")
	}
	nonce, payload := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, payload, nil)
	if err != nil {
		return "", errors.New("通道密钥解密失败，请重新填写")
	}
	return string(plain), nil
}

// maskSecret 生成脱敏展示值，只透露是否已配置与末尾少量字符。
func maskSecret(stored string) string {
	plain, err := decryptSecret(stored)
	if err != nil || plain == "" {
		if stored != "" {
			return "******"
		}
		return ""
	}
	runes := []rune(plain)
	if len(runes) <= 4 {
		return "******"
	}
	return "******" + string(runes[len(runes)-4:])
}
