// Package aes 提供基于标准库的 AES 加解密工具。
//
// 支持 AES-GCM、AES-CBC（PKCS#7 填充）以及基于 AES-GCM 与标准 Base64
// 的字符串加解密，全部实现仅依赖 Go 标准库。
package aes

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// GenerateKey 生成指定长度的随机 AES 密钥。
//
// 参数 bits 表示密钥的字节数，仅支持 16（AES-128）、24（AES-192）和
// 32（AES-256）三种长度，其他长度返回中文错误。密钥由 crypto/rand 生成。
//
// 示例：
//
//	key, err := aes.GenerateKey(32)
func GenerateKey(bits int) ([]byte, error) {
	if err := validateKeySize(bits); err != nil {
		return nil, err
	}
	key := make([]byte, bits)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("生成 AES 密钥失败：%w", err)
	}
	return key, nil
}

// EncryptGCM 使用 AES-GCM 模式加密明文，返回随机 nonce 前置的密文。
//
// 每次调用都会通过 crypto/rand 生成新的 nonce，因此同一明文每次加密的
// 结果都不同。密钥长度必须为 16、24 或 32 字节。
//
// 示例：
//
//	ciphertext, err := aes.EncryptGCM([]byte("hello"), key)
func EncryptGCM(plaintext, key []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("生成 GCM 随机 nonce 失败：%w", err)
	}
	ciphertext := make([]byte, 0, len(nonce)+len(plaintext)+gcm.Overhead())
	ciphertext = append(ciphertext, nonce...)
	ciphertext = gcm.Seal(ciphertext, nonce, plaintext, nil)
	return ciphertext, nil
}

// DecryptGCM 解密由 EncryptGCM 生成的密文。
//
// 密文的前若干字节为 nonce。密文过短、密钥长度不合法、密钥错误或认证
// 失败时均返回中文错误。
//
// 示例：
//
//	plaintext, err := aes.DecryptGCM(ciphertext, key)
func DecryptGCM(ciphertext, key []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize+gcm.Overhead() {
		return nil, fmt.Errorf("GCM 密文过短：至少需要 %d 字节", nonceSize+gcm.Overhead())
	}
	nonce := ciphertext[:nonceSize]
	plaintext, err := gcm.Open(nil, nonce, ciphertext[nonceSize:], nil)
	if err != nil {
		return nil, fmt.Errorf("GCM 解密失败：密钥错误或密文已被篡改：%w", err)
	}
	return plaintext, nil
}

// EncryptCBC 使用 AES-CBC 模式加密明文，并按 PKCS#7 规则填充。
//
// iv 的长度必须等于 AES 块大小（16 字节），密钥长度必须为 16、24 或
// 32 字节。CBC 模式不提供完整性认证，需要认证能力时请改用 GCM。
//
// 示例：
//
//	ciphertext, err := aes.EncryptCBC([]byte("hello"), key, iv)
func EncryptCBC(plaintext, key, iv []byte) ([]byte, error) {
	block, err := newBlock(key)
	if err != nil {
		return nil, err
	}
	if len(iv) != block.BlockSize() {
		return nil, fmt.Errorf(
			"CBC 的 IV 长度不合法：%d 字节，必须等于块大小 %d 字节",
			len(iv), block.BlockSize(),
		)
	}
	padded := pkcs7Pad(plaintext, block.BlockSize())
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)
	return ciphertext, nil
}

// DecryptCBC 解密由 EncryptCBC 生成的密文并移除 PKCS#7 填充。
//
// 密文长度必须大于 0 且为 AES 块大小（16 字节）的整数倍，iv 长度必须
// 等于块大小。密钥错误或密文被篡改导致填充非法时返回中文错误。
//
// 示例：
//
//	plaintext, err := aes.DecryptCBC(ciphertext, key, iv)
func DecryptCBC(ciphertext, key, iv []byte) ([]byte, error) {
	block, err := newBlock(key)
	if err != nil {
		return nil, err
	}
	if len(iv) != block.BlockSize() {
		return nil, fmt.Errorf(
			"CBC 的 IV 长度不合法：%d 字节，必须等于块大小 %d 字节",
			len(iv), block.BlockSize(),
		)
	}
	if len(ciphertext) == 0 {
		return nil, fmt.Errorf("CBC 密文长度不合法：不能为空")
	}
	if len(ciphertext)%block.BlockSize() != 0 {
		return nil, fmt.Errorf(
			"CBC 密文长度不合法：必须为块大小 %d 字节的整数倍",
			block.BlockSize(),
		)
	}
	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)
	return pkcs7Unpad(plaintext, block.BlockSize())
}

// EncryptString 使用 AES-GCM 加密字符串，并返回标准 Base64 编码的密文。
//
// 返回值可直接用于 JSON、配置或网络传输；解密请使用 DecryptString。
//
// 示例：
//
//	ciphertext, err := aes.EncryptString("hello", key)
func EncryptString(plaintext, key string) (string, error) {
	ciphertext, err := EncryptGCM([]byte(plaintext), []byte(key))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptString 解密由 EncryptString 生成的标准 Base64 密文。
//
// Base64 解码失败、密文过短、密钥错误或认证失败时均返回中文错误。
//
// 示例：
//
//	plaintext, err := aes.DecryptString(ciphertext, key)
func DecryptString(ciphertext, key string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败：%w", err)
	}
	plaintext, err := DecryptGCM(raw, []byte(key))
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// validateKeySize 校验 AES 密钥字节数是否为 16、24 或 32。
func validateKeySize(size int) error {
	switch size {
	case 16, 24, 32:
		return nil
	default:
		return fmt.Errorf(
			"AES 密钥长度不合法：%d 字节，仅支持 16、24、32 字节",
			size,
		)
	}
}

// newBlock 校验密钥并创建 AES 密码块。
func newBlock(key []byte) (cipher.Block, error) {
	if err := validateKeySize(len(key)); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("创建 AES 密码块失败：%w", err)
	}
	return block, nil
}

// newGCM 校验密钥并创建 AES-GCM 实例。
func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := newBlock(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建 AES-GCM 模式失败：%w", err)
	}
	return gcm, nil
}

// pkcs7Pad 按 PKCS#7 规则填充数据，且不修改原始切片。
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padded := make([]byte, len(data)+padding)
	copy(padded, data)
	for i := len(data); i < len(padded); i++ {
		padded[i] = byte(padding)
	}
	return padded
}

// pkcs7Unpad 校验并移除 PKCS#7 填充。
func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("CBC 解密失败：填充数据长度不合法")
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, fmt.Errorf("CBC 解密失败：密钥错误或密文已被篡改")
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, fmt.Errorf("CBC 解密失败：密钥错误或密文已被篡改")
		}
	}
	return data[:len(data)-padding], nil
}
