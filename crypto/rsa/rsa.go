// Package rsa 提供基于标准库的 RSA 加解密与 PEM 编解码工具。
//
// 支持 RSA-OAEP（SHA-256）加解密、基于标准 Base64 的字符串加解密，以及
// PKCS#1 私钥、PKIX 公钥的 PEM 编解码，全部实现仅依赖 Go 标准库。
package rsa

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
)

const (
	// minKeyBits 为 GenerateKey 允许的最小密钥位数。
	minKeyBits = 1024
	// privateKeyPEMType 为 PKCS#1 RSA 私钥的 PEM 类型。
	privateKeyPEMType = "RSA PRIVATE KEY"
	// publicKeyPEMType 为 PKIX 公钥的 PEM 类型。
	publicKeyPEMType = "PUBLIC KEY"
)

// GenerateKey 生成指定位数的 RSA 私钥。
//
// bits 为密钥位数，必须不小于 1024 位，否则返回中文错误。密钥由
// crypto/rand 生成，位数越大安全性越高但运算越慢，常用 2048 或 4096 位。
//
// 示例：
//
//	key, err := rsa.GenerateKey(2048)
func GenerateKey(bits int) (*rsa.PrivateKey, error) {
	if bits < minKeyBits {
		return nil, fmt.Errorf(
			"RSA 密钥位数不合法：%d 位，至少需要 %d 位",
			bits, minKeyBits,
		)
	}
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, fmt.Errorf("生成 RSA 密钥失败：%w", err)
	}
	return key, nil
}

// EncryptOAEP 使用 RSA-OAEP（SHA-256）加密明文。
//
// 明文长度受密钥位数限制：最大长度为密钥字节数减去 2 倍 SHA-256 摘要长度
// 再减 2，例如 1024 位密钥最多加密 62 字节。明文过长、公钥为空或加密失败
// 时返回中文错误。
//
// 示例：
//
//	ciphertext, err := rsa.EncryptOAEP([]byte("hello"), publicKey)
func EncryptOAEP(plaintext []byte, publicKey *rsa.PublicKey) ([]byte, error) {
	if publicKey == nil || publicKey.N == nil {
		return nil, fmt.Errorf("RSA 公钥不合法：不能为空")
	}
	maxLen := publicKey.Size() - 2*sha256.Size - 2
	if maxLen < 0 {
		return nil, fmt.Errorf("RSA 公钥位数过小，无法使用 OAEP 加密")
	}
	if len(plaintext) > maxLen {
		return nil, fmt.Errorf(
			"明文过长：RSA-OAEP（SHA-256）最多加密 %d 字节，当前为 %d 字节",
			maxLen, len(plaintext),
		)
	}
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, plaintext, nil)
	if err != nil {
		return nil, fmt.Errorf("RSA-OAEP 加密失败：%w", err)
	}
	return ciphertext, nil
}

// DecryptOAEP 解密由 EncryptOAEP 生成的密文。
//
// 密文长度必须等于私钥的字节数。私钥为空、密文长度不合法、私钥错误或密文
// 被篡改时均返回中文错误。
//
// 示例：
//
//	plaintext, err := rsa.DecryptOAEP(ciphertext, privateKey)
func DecryptOAEP(ciphertext []byte, privateKey *rsa.PrivateKey) ([]byte, error) {
	if privateKey == nil {
		return nil, fmt.Errorf("RSA 私钥不合法：不能为空")
	}
	if len(ciphertext) != privateKey.Size() {
		return nil, fmt.Errorf(
			"RSA 密文长度不合法：期望 %d 字节，实际为 %d 字节",
			privateKey.Size(), len(ciphertext),
		)
	}
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("RSA-OAEP 解密失败：私钥错误或密文已被篡改：%w", err)
	}
	return plaintext, nil
}

// EncryptString 使用 RSA-OAEP 加密字符串，并返回标准 Base64 编码的密文。
//
// 返回值可直接用于 JSON、配置或网络传输；解密请使用 DecryptString。
// 明文的字节长度同样受密钥位数限制，过长时返回中文错误。
//
// 示例：
//
//	ciphertext, err := rsa.EncryptString("hello", publicKey)
func EncryptString(plaintext string, publicKey *rsa.PublicKey) (string, error) {
	ciphertext, err := EncryptOAEP([]byte(plaintext), publicKey)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptString 解密由 EncryptString 生成的标准 Base64 密文。
//
// Base64 解码失败、密文长度不合法、私钥为空、私钥错误或密文被篡改时均
// 返回中文错误。
//
// 示例：
//
//	plaintext, err := rsa.DecryptString(ciphertext, privateKey)
func DecryptString(ciphertext string, privateKey *rsa.PrivateKey) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败：%w", err)
	}
	plaintext, err := DecryptOAEP(raw, privateKey)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// EncodePrivateKeyPEM 将 RSA 私钥编码为 PKCS#1 格式的 PEM 数据。
//
// PEM 类型为 "RSA PRIVATE KEY"，可直接写入文件或配置。私钥为空时返回
// 中文错误。
//
// 示例：
//
//	pemData, err := rsa.EncodePrivateKeyPEM(privateKey)
func EncodePrivateKeyPEM(key *rsa.PrivateKey) ([]byte, error) {
	if key == nil {
		return nil, fmt.Errorf("RSA 私钥不合法：不能为空")
	}
	der := x509.MarshalPKCS1PrivateKey(key)
	pemData := pem.EncodeToMemory(&pem.Block{Type: privateKeyPEMType, Bytes: der})
	if pemData == nil {
		return nil, fmt.Errorf("编码 RSA 私钥 PEM 失败")
	}
	return pemData, nil
}

// EncodePublicKeyPEM 将 RSA 公钥编码为 PKIX 格式的 PEM 数据。
//
// PEM 类型为 "PUBLIC KEY"，可直接写入文件或配置。公钥为空或编码失败时
// 返回中文错误。
//
// 示例：
//
//	pemData, err := rsa.EncodePublicKeyPEM(publicKey)
func EncodePublicKeyPEM(key *rsa.PublicKey) ([]byte, error) {
	if key == nil {
		return nil, fmt.Errorf("RSA 公钥不合法：不能为空")
	}
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return nil, fmt.Errorf("编码 RSA 公钥失败：%w", err)
	}
	pemData := pem.EncodeToMemory(&pem.Block{Type: publicKeyPEMType, Bytes: der})
	if pemData == nil {
		return nil, fmt.Errorf("编码 RSA 公钥 PEM 失败")
	}
	return pemData, nil
}

// ParsePrivateKeyPEM 解析 PEM 格式的 RSA 私钥。
//
// 同时支持 PKCS#1（类型 "RSA PRIVATE KEY"）与 PKCS#8（类型 "PRIVATE KEY"）
// 两种编码。PEM 数据非法、密钥格式错误或不是 RSA 私钥时返回中文错误。
//
// 示例：
//
//	privateKey, err := rsa.ParsePrivateKeyPEM(pemData)
func ParsePrivateKeyPEM(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("解析 PEM 失败：未找到合法的 PEM 数据")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf(
			"解析 RSA 私钥 PEM 失败：数据不是合法的 PKCS#1 或 PKCS#8 私钥",
		)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("解析 RSA 私钥 PEM 失败：私钥不是 RSA 类型")
	}
	return key, nil
}

// ParsePublicKeyPEM 解析 PEM 格式的 RSA 公钥。
//
// 同时支持 PKIX（类型 "PUBLIC KEY"）与 PKCS#1（类型 "RSA PUBLIC KEY"）
// 两种编码。PEM 数据非法、密钥格式错误或不是 RSA 公钥时返回中文错误。
//
// 示例：
//
//	publicKey, err := rsa.ParsePublicKeyPEM(pemData)
func ParsePublicKeyPEM(data []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("解析 PEM 失败：未找到合法的 PEM 数据")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		if key, pkcs1Err := x509.ParsePKCS1PublicKey(block.Bytes); pkcs1Err == nil {
			return key, nil
		}
		return nil, fmt.Errorf(
			"解析 RSA 公钥 PEM 失败：数据不是合法的 PKIX 或 PKCS#1 公钥",
		)
	}
	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("解析 RSA 公钥 PEM 失败：公钥不是 RSA 类型")
	}
	return key, nil
}
