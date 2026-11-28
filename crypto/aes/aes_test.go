package aes_test

import (
	"bytes"
	"crypto/aes"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"unicode"

	ownaes "github.com/black1552/go-utils/crypto/aes"
)

// assertChineseError 断言错误非空且包含中文提示。
func assertChineseError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("期望返回错误，实际返回 nil")
	}
	for _, r := range err.Error() {
		if unicode.Is(unicode.Han, r) {
			return
		}
	}
	t.Fatalf("错误信息中不含中文：%v", err)
}

func TestGenerateKey(t *testing.T) {
	for _, size := range []int{16, 24, 32} {
		key, err := ownaes.GenerateKey(size)
		if err != nil {
			t.Fatalf("GenerateKey(%d) 失败：%v", size, err)
		}
		if len(key) != size {
			t.Errorf("GenerateKey(%d) 返回长度为 %d，期望 %d", size, len(key), size)
		}
	}

	// 两次生成 32 字节密钥应不同。
	key1, err := ownaes.GenerateKey(32)
	if err != nil {
		t.Fatalf("GenerateKey(32) 失败：%v", err)
	}
	key2, err := ownaes.GenerateKey(32)
	if err != nil {
		t.Fatalf("GenerateKey(32) 失败：%v", err)
	}
	if bytes.Equal(key1, key2) {
		t.Error("两次生成的 AES 密钥相同，随机性异常")
	}

	for _, size := range []int{-32, -1, 0, 1, 8, 15, 17, 23, 25, 31, 33, 64, 128} {
		_, err := ownaes.GenerateKey(size)
		assertChineseError(t, err)
	}
}

func TestEncryptGCMRoundTrip(t *testing.T) {
	keys := map[int][]byte{
		16: bytes.Repeat([]byte{0x01}, 16),
		24: bytes.Repeat([]byte{0x02}, 24),
		32: bytes.Repeat([]byte{0x03}, 32),
	}
	plaintexts := [][]byte{
		[]byte("hello"),
		[]byte("你好，世界"),
		{},
		[]byte("emoji 😀 与换行\n"),
		bytes.Repeat([]byte{0x00, 0xff, 0x7f, 0x80}, 64),
	}
	for size, key := range keys {
		for _, plaintext := range plaintexts {
			ciphertext1, err := ownaes.EncryptGCM(plaintext, key)
			if err != nil {
				t.Fatalf("AES-%d EncryptGCM 失败：%v", size, err)
			}
			ciphertext2, err := ownaes.EncryptGCM(plaintext, key)
			if err != nil {
				t.Fatalf("AES-%d EncryptGCM 失败：%v", size, err)
			}
			if bytes.Equal(ciphertext1, ciphertext2) {
				t.Errorf("AES-%d 对 %q 的两次 GCM 加密结果相同，nonce 未随机化", size, plaintext)
			}
			if len(ciphertext1) <= len(plaintext) {
				t.Errorf("AES-%d GCM 密文长度 %d 未包含 nonce 与认证标签", size, len(ciphertext1))
			}

			got, err := ownaes.DecryptGCM(ciphertext1, key)
			if err != nil {
				t.Fatalf("AES-%d DecryptGCM 失败：%v", size, err)
			}
			if !bytes.Equal(got, plaintext) {
				t.Errorf("AES-%d GCM 往返结果 = %q，期望 %q", size, got, plaintext)
			}
		}
	}
}

func TestEncryptGCMErrors(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 32)
	wrongKey := bytes.Repeat([]byte{0x22}, 32)

	_, err := ownaes.EncryptGCM([]byte("hello"), key[:31])
	assertChineseError(t, err)

	ciphertext, err := ownaes.EncryptGCM([]byte("hello"), key)
	if err != nil {
		t.Fatalf("EncryptGCM 失败：%v", err)
	}

	_, err = ownaes.DecryptGCM(ciphertext, key[:15])
	assertChineseError(t, err)

	for _, short := range [][]byte{nil, {}, make([]byte, 12), make([]byte, 27)} {
		_, err = ownaes.DecryptGCM(short, key)
		assertChineseError(t, err)
	}

	_, err = ownaes.DecryptGCM(ciphertext, wrongKey)
	assertChineseError(t, err)

	tampered := bytes.Clone(ciphertext)
	tampered[len(tampered)-1] ^= 0x01
	_, err = ownaes.DecryptGCM(tampered, key)
	assertChineseError(t, err)
}

func TestEncryptCBCRoundTrip(t *testing.T) {
	keys := map[int][]byte{
		16: bytes.Repeat([]byte{0x11}, 16),
		24: bytes.Repeat([]byte{0x22}, 24),
		32: bytes.Repeat([]byte{0x33}, 32),
	}
	plaintexts := [][]byte{
		[]byte("hello"),
		[]byte("你好，世界"),
		{},
		[]byte("1234567890abcdef"),  // 恰好一个块，填充整块
		[]byte("1234567890abcdefg"), // 多出 1 字节
		bytes.Repeat([]byte("CBC 中文测试数据"), 10),
	}
	for size, key := range keys {
		for _, plaintext := range plaintexts {
			iv1 := make([]byte, aes.BlockSize)
			if _, err := rand.Read(iv1); err != nil {
				t.Fatalf("生成 IV 失败：%v", err)
			}
			ciphertext1, err := ownaes.EncryptCBC(plaintext, key, iv1)
			if err != nil {
				t.Fatalf("AES-%d EncryptCBC 失败：%v", size, err)
			}

			iv2 := make([]byte, aes.BlockSize)
			if _, err := rand.Read(iv2); err != nil {
				t.Fatalf("生成 IV 失败：%v", err)
			}
			ciphertext2, err := ownaes.EncryptCBC(plaintext, key, iv2)
			if err != nil {
				t.Fatalf("AES-%d EncryptCBC 失败：%v", size, err)
			}
			if bytes.Equal(ciphertext1, ciphertext2) {
				t.Errorf("AES-%d 使用不同随机 IV 加密 %q 得到相同密文", size, plaintext)
			}
			if len(ciphertext1)%aes.BlockSize != 0 || len(ciphertext1) == 0 {
				t.Errorf("AES-%d CBC 密文长度 %d 不是合法的块大小整数倍", size, len(ciphertext1))
			}

			got, err := ownaes.DecryptCBC(ciphertext1, key, iv1)
			if err != nil {
				t.Fatalf("AES-%d DecryptCBC 失败：%v", size, err)
			}
			if !bytes.Equal(got, plaintext) {
				t.Errorf("AES-%d CBC 往返结果 = %q，期望 %q", size, got, plaintext)
			}
		}
	}
}

func TestEncryptCBCErrors(t *testing.T) {
	key := bytes.Repeat([]byte{0x44}, 32)
	wrongKey := bytes.Repeat([]byte{0x55}, 32)
	iv := []byte("0123456789abcdef")
	plaintext := []byte("CBC 模式敏感数据：你好，世界！")

	for _, badIV := range [][]byte{nil, {}, make([]byte, 8), make([]byte, 15), make([]byte, 17)} {
		_, err := ownaes.EncryptCBC(plaintext, key, badIV)
		assertChineseError(t, err)
	}

	ciphertext, err := ownaes.EncryptCBC(plaintext, key, iv)
	if err != nil {
		t.Fatalf("EncryptCBC 失败：%v", err)
	}

	for _, badIV := range [][]byte{nil, {}, make([]byte, 8), make([]byte, 15), make([]byte, 17)} {
		_, err := ownaes.DecryptCBC(ciphertext, key, badIV)
		assertChineseError(t, err)
	}

	// 固定 IV、固定明文和错误的同长度密钥，错误信息应可稳定检测到非法填充。
	_, err = ownaes.DecryptCBC(ciphertext, wrongKey, iv)
	assertChineseError(t, err)

	for _, badCiphertext := range [][]byte{
		nil,
		{},
		ciphertext[:len(ciphertext)-1],
		append(bytes.Clone(ciphertext), 0x00),
	} {
		_, err := ownaes.DecryptCBC(badCiphertext, key, iv)
		assertChineseError(t, err)
	}

	// 翻转倒数第二个密文块的最后一个字节，必然改变最后一个明文块的填充字节。
	// 填充值 p 会变为 255-p（p 为 1..16），从而稳定得到非法填充。
	tampered := bytes.Clone(ciphertext)
	tampered[len(tampered)-aes.BlockSize-1] ^= 0xff
	_, err = ownaes.DecryptCBC(tampered, key, iv)
	assertChineseError(t, err)

	_, err = ownaes.DecryptCBC(ciphertext, key[:16], iv)
	assertChineseError(t, err)
}

func TestEncryptStringRoundTrip(t *testing.T) {
	keys := []string{
		strings.Repeat("a", 16),
		strings.Repeat("b", 24),
		strings.Repeat("c", 32),
	}
	plaintexts := []string{
		"",
		"hello",
		"你好，世界",
		"emoji 😀 与符号 &%",
		strings.Repeat("长文本", 50),
	}
	for _, key := range keys {
		for _, plaintext := range plaintexts {
			ciphertext, err := ownaes.EncryptString(plaintext, key)
			if err != nil {
				t.Fatalf("EncryptString(%q) 失败：%v", plaintext, err)
			}
			if ciphertext == "" {
				t.Errorf("EncryptString(%q) 返回空密文", plaintext)
			}
			if _, err := base64.StdEncoding.DecodeString(ciphertext); err != nil {
				t.Errorf("EncryptString(%q) 返回值不是标准 Base64：%v", plaintext, err)
			}

			got, err := ownaes.DecryptString(ciphertext, key)
			if err != nil {
				t.Fatalf("DecryptString 失败：%v", err)
			}
			if got != plaintext {
				t.Errorf("字符串往返结果 = %q，期望 %q", got, plaintext)
			}
		}
	}

	key := strings.Repeat("d", 32)
	first, err := ownaes.EncryptString("hello", key)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	second, err := ownaes.EncryptString("hello", key)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	if first == second {
		t.Error("字符串 GCM 加密未使用随机 nonce，两次密文相同")
	}
}

func TestDecryptStringInvalidBase64(t *testing.T) {
	key := strings.Repeat("e", 32)
	for _, ciphertext := range []string{
		"not base64!",
		"a",
		"%%%%",
		"你好",
	} {
		_, err := ownaes.DecryptString(ciphertext, key)
		assertChineseError(t, err)
	}

	_, err := ownaes.DecryptString("", key)
	assertChineseError(t, err)

	ciphertext, err := ownaes.EncryptString("hello", key)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	if _, err := ownaes.DecryptString(ciphertext, key[:31]); err == nil {
		t.Error("使用非法长度密钥解密字符串应返回错误")
	}
}
