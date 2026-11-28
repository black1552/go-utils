// Package des 提供基于标准库的 DES 与 3DES 加解密工具。
//
// 支持 DES-CBC、3DES-CBC（PKCS#7 填充）以及随机 IV 前置、标准 Base64
// 编码的字符串加解密，全部实现仅依赖 Go 标准库。
//
// DES 与 3DES 已不属于现代推荐的加密算法，仅建议用于兼容既有系统；
// 新系统请优先选用 AES 等算法。
package des

import (
	"crypto/cipher"
	"crypto/des"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

const (
	// desKeySize 为 DES 密钥的字节数。
	desKeySize = 8
	// tripleDESKeySize 为 3DES（EDE）密钥的字节数。
	tripleDESKeySize = 24
	// blockSize 为 DES 与 3DES 的块大小，二者均为 8 字节。
	blockSize = des.BlockSize
)

// EncryptCBC 使用 DES 或 3DES 的 CBC 模式加密明文，并按 PKCS#7 规则填充。
//
// key 长度为 8 字节时使用 DES，长度为 24 字节时使用 3DES；iv 长度必须
// 等于块大小（8 字节）。CBC 模式不提供完整性认证，需要认证能力时请改用
// 带认证的加密模式。
//
// 示例：
//
//	ciphertext, err := des.EncryptCBC([]byte("hello"), key, iv)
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
// key 长度为 8 字节时使用 DES，长度为 24 字节时使用 3DES；iv 长度必须
// 等于块大小（8 字节）。密文不能为空且长度必须为块大小的整数倍。密钥错误
// 或密文被篡改导致填充非法时返回中文错误。
//
// 示例：
//
//	plaintext, err := des.DecryptCBC(ciphertext, key, iv)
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
		return nil, fmt.Errorf("CBC 密文过短：不能为空")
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

// EncryptString 使用 CBC 模式加密字符串，返回随机 IV 前置的标准 Base64 密文。
//
// 每次调用都会通过 crypto/rand 生成新的 8 字节 IV 并置于密文之前，因此
// 同一明文每次加密的结果都不同。key 长度必须为 8 字节（DES）或 24 字节
// （3DES）。返回值可直接用于 JSON、配置或网络传输。
//
// 示例：
//
//	ciphertext, err := des.EncryptString("hello", key)
func EncryptString(plaintext, key string) (string, error) {
	iv := make([]byte, blockSize)
	if _, err := rand.Read(iv); err != nil {
		return "", fmt.Errorf("生成 DES 随机 IV 失败：%w", err)
	}
	ciphertext, err := EncryptCBC([]byte(plaintext), []byte(key), iv)
	if err != nil {
		return "", err
	}
	raw := make([]byte, 0, len(iv)+len(ciphertext))
	raw = append(raw, iv...)
	raw = append(raw, ciphertext...)
	return base64.StdEncoding.EncodeToString(raw), nil
}

// DecryptString 解密由 EncryptString 生成的标准 Base64 密文。
//
// 密文解码后前 8 字节为 IV，其余为 CBC 密文。Base64 解码失败、密文过短、
// 密钥长度不合法、密钥错误或填充非法时均返回中文错误。
//
// 示例：
//
//	plaintext, err := des.DecryptString(ciphertext, key)
func DecryptString(ciphertext, key string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败：%w", err)
	}
	if len(raw) < 2*blockSize {
		return "", fmt.Errorf(
			"密文过短：至少需要 %d 字节（%d 字节 IV 与 %d 字节密文块）",
			2*blockSize, blockSize, blockSize,
		)
	}
	plaintext, err := DecryptCBC(raw[blockSize:], []byte(key), raw[:blockSize])
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// newBlock 校验密钥长度并创建 DES 或 3DES 密码块。
func newBlock(key []byte) (cipher.Block, error) {
	switch len(key) {
	case desKeySize:
		block, err := des.NewCipher(key)
		if err != nil {
			return nil, fmt.Errorf("创建 DES 密码块失败：%w", err)
		}
		return block, nil
	case tripleDESKeySize:
		block, err := des.NewTripleDESCipher(key)
		if err != nil {
			return nil, fmt.Errorf("创建 3DES 密码块失败：%w", err)
		}
		return block, nil
	default:
		return nil, fmt.Errorf(
			"DES/3DES 密钥长度不合法：%d 字节，仅支持 %d 字节（DES）或 %d 字节（3DES）",
			len(key), desKeySize, tripleDESKeySize,
		)
	}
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
		return nil, fmt.Errorf("CBC 解密失败：填充非法，数据长度不合法")
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, fmt.Errorf("CBC 解密失败：填充非法，密钥错误或密文已被篡改")
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, fmt.Errorf("CBC 解密失败：填充非法，密钥错误或密文已被篡改")
		}
	}
	return data[:len(data)-padding], nil
}
