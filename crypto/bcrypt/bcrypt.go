// Package bcrypt 提供 bcrypt 密码哈希与校验工具。
package bcrypt

import (
	"fmt"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword 使用 bcrypt 生成密码哈希
//
// 示例：
//
//	hash, err := bcrypt.HashPassword("123456")
func HashPassword(password string) (string, error) {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("加密失败：%v", err)
	}
	return string(hashPassword), nil
}

// ValidPassword 校验明文密码与 bcrypt 哈希是否匹配
//
// 示例：
//
//	err = bcrypt.ValidPassword(hash, "123456") // 返回 nil 表示匹配
func ValidPassword(hashPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	if err != nil {
		return fmt.Errorf("密码不匹配：%v", err)
	}
	return nil
}

// Md5Password 返回密码的 MD5 字符串，失败时返回空字符串
//
// 示例：
//
//	sum := bcrypt.Md5Password("123456") // 32 位小写十六进制字符串
func Md5Password(password string) string {
	md5pass, err := gmd5.EncryptString(password)
	if err != nil {
		return ""
	}
	return md5pass
}
