package crypto

import (
	"encoding/hex"
	"fmt"

	"github.com/emmansun/gmsm/sm4"
)

// SM4Crypt SM4-CBC 加解密工具
// 与 Android 端 SM4Crypt 对应

// SM4EncryptCBC SM4-CBC 加密
// 输入：明文 []byte，密钥 []byte（16字节）
// 输出：Hex 编码的密文字符串
// 与 Android 端 SM4Crypt.encrypt() 对应
func SM4EncryptCBC(plaintext, key []byte) (string, error) {
	if len(key) != 16 {
		return "", fmt.Errorf("SM4 key must be 16 bytes, got %d", len(key))
	}
	block, err := sm4.NewCipher(key)
	if err != nil {
		return "", err
	}

	// PKCS7 填充
	blockSize := block.BlockSize()
	padding := blockSize - len(plaintext)%blockSize
	padText := make([]byte, padding)
	for i := range padText {
		padText[i] = byte(padding)
	}
	plaintext = append(plaintext, padText...)

	// CBC 模式：使用全零 IV（与 Android 端 SM4Crypt 一致）
	iv := make([]byte, blockSize)
	ciphertext := make([]byte, len(plaintext))

	// 手动 CBC 模式
	for bs := 0; bs < len(plaintext); bs += blockSize {
		for i := 0; i < blockSize; i++ {
			plaintext[bs+i] ^= iv[i]
		}
		block.Encrypt(ciphertext[bs:bs+blockSize], plaintext[bs:bs+blockSize])
		copy(iv, ciphertext[bs:bs+blockSize])
	}

	return hex.EncodeToString(ciphertext), nil
}

// SM4DecryptCBC SM4-CBC 解密
// 输入：Hex 编码的密文字符串，密钥 []byte（16字节）
// 输出：明文 []byte
// 与 Android 端 SM4Crypt.decrypt() 对应
func SM4DecryptCBC(cipherHex string, key []byte) ([]byte, error) {
	if len(key) != 16 {
		return nil, fmt.Errorf("SM4 key must be 16 bytes, got %d", len(key))
	}
	ciphertext, err := hex.DecodeString(cipherHex)
	if err != nil {
		return nil, err
	}

	block, err := sm4.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	if len(ciphertext)%blockSize != 0 {
		return nil, fmt.Errorf("ciphertext length %d is not a multiple of block size %d", len(ciphertext), blockSize)
	}

	// CBC 模式：使用全零 IV
	iv := make([]byte, blockSize)
	plaintext := make([]byte, len(ciphertext))

	for bs := 0; bs < len(ciphertext); bs += blockSize {
		block.Decrypt(plaintext[bs:bs+blockSize], ciphertext[bs:bs+blockSize])
		for i := 0; i < blockSize; i++ {
			plaintext[bs+i] ^= iv[i]
		}
		copy(iv, ciphertext[bs:bs+blockSize])
	}

	// 去除 PKCS7 填充
	padding := int(plaintext[len(plaintext)-1])
	if padding > blockSize || padding == 0 {
		return nil, fmt.Errorf("invalid padding: %d", padding)
	}
	for i := len(plaintext) - padding; i < len(plaintext); i++ {
		if plaintext[i] != byte(padding) {
			return nil, fmt.Errorf("invalid padding at position %d", i)
		}
	}
	plaintext = plaintext[:len(plaintext)-padding]

	return plaintext, nil
}