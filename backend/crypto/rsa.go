package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
)

// RSACrypt RSA 加解密工具
// 与 Android 端 RSACrypt 对应

// ParseRSAPublicKey 解析 PEM 格式的 RSA 公钥
func ParseRSAPublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to parse PEM block")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not a RSA public key")
	}
	return rsaPub, nil
}

// ParseRSAPrivateKey 解析 PEM 格式的 RSA 私钥
func ParseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to parse PEM block")
	}
	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// 尝试 PKCS1
		priv, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		return priv.(*rsa.PrivateKey), nil
	}
	rsaPriv, ok := priv.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not a RSA private key")
	}
	return rsaPriv, nil
}

// EncryptByPublicKey 使用公钥加密
// 先用 Base64 编码原文，再用 RSA 公钥加密
// 与 Android 端 RSACrypt.encryptByPublicKey() 对应
func EncryptByPublicKey(data string, publicKey *rsa.PublicKey) (string, error) {
	// 先 Base64 编码
	b64Data := base64.StdEncoding.EncodeToString([]byte(data))
	// RSA 加密（OAEP with SHA-256）
	encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, []byte(b64Data), nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// DecryptByPrivateKey 使用私钥解密
// RSA 解密后，再 Base64 解码
// 与 Android 端 RSACrypt.decryptByPrivateKey() 对应
func DecryptByPrivateKey(data string, privateKey *rsa.PrivateKey) (string, error) {
	encrypted, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	decrypted, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, encrypted, nil)
	if err != nil {
		return "", err
	}
	b64Decoded, err := base64.StdEncoding.DecodeString(string(decrypted))
	if err != nil {
		return "", err
	}
	return string(b64Decoded), nil
}

// EncryptByPrivateKey 使用私钥加密（服务端响应用）
func EncryptByPrivateKey(data string, privateKey *rsa.PrivateKey) (string, error) {
	b64Data := base64.StdEncoding.EncodeToString([]byte(data))
	encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, privateKey, []byte(b64Data), nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// DecryptByPublicKey 使用公钥解密（客户端解密服务端响应用）
func DecryptByPublicKey(data string, publicKey *rsa.PublicKey) (string, error) {
	encrypted, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	decrypted, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, publicKey, encrypted, nil)
	if err != nil {
		return "", err
	}
	b64Decoded, err := base64.StdEncoding.DecodeString(string(decrypted))
	if err != nil {
		return "", err
	}
	return string(b64Decoded), nil
}

// GenerateRSAKeyPair 生成 RSA 密钥对
func GenerateRSAKeyPair(bits int) (publicKeyPEM, privateKeyPEM string, err error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return "", "", err
	}

	// 导出私钥 PKCS8
	privBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return "", "", err
	}
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})
	privateKeyPEM = string(privPEM)

	// 导出公钥
	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})
	publicKeyPEM = string(pubPEM)

	return publicKeyPEM, privateKeyPEM, nil
}