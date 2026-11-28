package des_test

import (
	"bytes"
	"crypto/des"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"unicode"

	owndes "github.com/black1552/go-utils/crypto/des"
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

// randomIV 生成一个随机的 DES 块大小 IV。
func randomIV(t *testing.T) []byte {
	t.Helper()
	iv := make([]byte, des.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		t.Fatalf("生成随机 IV 失败：%v", err)
	}
	return iv
}

func TestEncryptCBCRoundTrip(t *testing.T) {
	keys := map[string][]byte{
		"DES":  bytes.Repeat([]byte{0x11}, 8),
		"3DES": bytes.Repeat([]byte{0x22}, 24),
	}
	plaintexts := [][]byte{
		nil,
		{},
		[]byte("hello"),
		[]byte("你好，世界"),
		[]byte("12345678"),  // 恰好一个块，填充整块
		[]byte("123456789"), // 多出 1 字节
		[]byte("emoji 😀 与换行\n"),
		bytes.Repeat([]byte{0x00, 0xff, 0x7f, 0x80}, 16),
		bytes.Repeat([]byte("DES 中文测试数据"), 10),
	}
	for name, key := range keys {
		for _, plaintext := range plaintexts {
			iv1 := randomIV(t)
			ciphertext1, err := owndes.EncryptCBC(plaintext, key, iv1)
			if err != nil {
				t.Fatalf("%s EncryptCBC 失败：%v", name, err)
			}
			if len(ciphertext1) == 0 || len(ciphertext1)%des.BlockSize != 0 {
				t.Errorf("%s 密文长度 %d 不是合法的块大小整数倍", name, len(ciphertext1))
			}

			iv2 := randomIV(t)
			ciphertext2, err := owndes.EncryptCBC(plaintext, key, iv2)
			if err != nil {
				t.Fatalf("%s EncryptCBC 失败：%v", name, err)
			}
			if bytes.Equal(ciphertext1, ciphertext2) {
				t.Errorf("%s 使用不同随机 IV 加密 %q 得到相同密文", name, plaintext)
			}

			got, err := owndes.DecryptCBC(ciphertext1, key, iv1)
			if err != nil {
				t.Fatalf("%s DecryptCBC 失败：%v", name, err)
			}
			if !bytes.Equal(got, plaintext) {
				t.Errorf("%s CBC 往返结果 = %q，期望 %q", name, got, plaintext)
			}
		}
	}
}

func TestEncryptStringRoundTrip(t *testing.T) {
	keys := []string{
		strings.Repeat("k", 8),
		strings.Repeat("k", 24),
	}
	plaintexts := []string{
		"",
		"hello",
		"你好，世界",
		"emoji 😀 与符号 &%",
		strings.Repeat("长文本字符串", 50),
	}
	for _, key := range keys {
		for _, plaintext := range plaintexts {
			ciphertext, err := owndes.EncryptString(plaintext, key)
			if err != nil {
				t.Fatalf("EncryptString(%q) 失败：%v", plaintext, err)
			}
			if ciphertext == "" {
				t.Errorf("EncryptString(%q) 返回空密文", plaintext)
			}
			raw, err := base64.StdEncoding.DecodeString(ciphertext)
			if err != nil {
				t.Fatalf("EncryptString(%q) 返回值不是标准 Base64：%v", plaintext, err)
			}
			if len(raw) < 2*des.BlockSize || (len(raw)-des.BlockSize)%des.BlockSize != 0 {
				t.Errorf("EncryptString(%q) 解码后长度 %d 不包含合法 IV 与密文块", plaintext, len(raw))
			}

			got, err := owndes.DecryptString(ciphertext, key)
			if err != nil {
				t.Fatalf("DecryptString 失败：%v", err)
			}
			if got != plaintext {
				t.Errorf("字符串往返结果 = %q，期望 %q", got, plaintext)
			}
		}
	}

	key := strings.Repeat("d", 24)
	first, err := owndes.EncryptString("hello", key)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	second, err := owndes.EncryptString("hello", key)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	if first == second {
		t.Error("字符串加密未使用随机 IV，两次密文相同")
	}
}

func TestEncryptCBCErrors(t *testing.T) {
	key := bytes.Repeat([]byte{0x44}, 24)
	iv := []byte("01234567")
	plaintext := []byte("CBC 错误测试")

	// 非法密钥长度：既不是 DES 的 8 字节，也不是 3DES 的 24 字节。
	for _, badKey := range [][]byte{
		nil,
		{},
		make([]byte, 1),
		make([]byte, 7),
		make([]byte, 9),
		make([]byte, 16),
		make([]byte, 23),
		make([]byte, 25),
		make([]byte, 32),
	} {
		_, err := owndes.EncryptCBC(plaintext, badKey, iv)
		assertChineseError(t, err)
	}

	// 非法 IV 长度：必须等于块大小 8 字节。
	for _, badIV := range [][]byte{
		nil,
		{},
		make([]byte, 4),
		make([]byte, 7),
		make([]byte, 9),
		make([]byte, 16),
	} {
		_, err := owndes.EncryptCBC(plaintext, key, badIV)
		assertChineseError(t, err)
	}

	ciphertext, err := owndes.EncryptCBC(plaintext, key, iv)
	if err != nil {
		t.Fatalf("EncryptCBC 失败：%v", err)
	}

	for _, badIV := range [][]byte{
		nil,
		{},
		make([]byte, 7),
		make([]byte, 9),
		make([]byte, 16),
	} {
		_, err := owndes.DecryptCBC(ciphertext, key, badIV)
		assertChineseError(t, err)
	}

	for _, badKey := range [][]byte{
		nil,
		{},
		make([]byte, 7),
		make([]byte, 9),
		make([]byte, 16),
		make([]byte, 23),
		make([]byte, 25),
	} {
		_, err := owndes.DecryptCBC(ciphertext, badKey, iv)
		assertChineseError(t, err)
	}

	// 错误密钥内容不应还原出原始明文。
	wrongKey := bytes.Repeat([]byte{0x55}, 24)
	if got, err := owndes.DecryptCBC(ciphertext, wrongKey, iv); err == nil && bytes.Equal(got, plaintext) {
		t.Error("使用错误密钥解密得到了原始明文")
	}

	// 空密文与长度不是块大小整数倍的密文。
	_, err = owndes.DecryptCBC(nil, key, iv)
	assertChineseError(t, err)
	if !strings.Contains(err.Error(), "过短") {
		t.Errorf("空密文错误信息未提示过短：%v", err)
	}
	for _, badCiphertext := range [][]byte{
		{},
		ciphertext[:len(ciphertext)-1],
		append(bytes.Clone(ciphertext), 0x00),
	} {
		_, err := owndes.DecryptCBC(badCiphertext, key, iv)
		assertChineseError(t, err)
	}

	// 翻转倒数第二个密文块的最后一个字节，必然改变最后一个明文块的填充
	// 字节：填充值 p 会变为 255-p（p 为 1..8），从而稳定得到非法填充。
	tampered := bytes.Clone(ciphertext)
	tampered[len(tampered)-des.BlockSize-1] ^= 0xff
	_, err = owndes.DecryptCBC(tampered, key, iv)
	assertChineseError(t, err)
	if !strings.Contains(err.Error(), "填充") {
		t.Errorf("篡改密文的错误信息未提示填充非法：%v", err)
	}
}

func TestDecryptStringErrors(t *testing.T) {
	key := strings.Repeat("e", 24)
	for _, ciphertext := range []string{
		"not base64!",
		"a",
		"%%%%",
		"你好",
	} {
		_, err := owndes.DecryptString(ciphertext, key)
		assertChineseError(t, err)
	}

	// 空密文与解码后不足一个 IV 加一个密文块的数据。
	_, err := owndes.DecryptString("", key)
	assertChineseError(t, err)
	if !strings.Contains(err.Error(), "过短") {
		t.Errorf("空字符串密文错误信息未提示过短：%v", err)
	}
	for _, short := range [][]byte{
		{},
		make([]byte, 8),
		make([]byte, 15),
	} {
		encoded := base64.StdEncoding.EncodeToString(short)
		_, err := owndes.DecryptString(encoded, key)
		assertChineseError(t, err)
	}

	ciphertext, err := owndes.EncryptString("hello", key)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}

	// 篡改最后一个密文块的最后一个字节，填充值 p 变为 255-p，必然非法。
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		t.Fatalf("Base64 解码失败：%v", err)
	}
	raw[len(raw)-1] ^= 0xff
	_, err = owndes.DecryptString(base64.StdEncoding.EncodeToString(raw), key)
	assertChineseError(t, err)
	if !strings.Contains(err.Error(), "填充") {
		t.Errorf("篡改字符串密文的错误信息未提示填充非法：%v", err)
	}

	// 长度不合法的密钥。
	_, err = owndes.DecryptString(ciphertext, key[:16])
	assertChineseError(t, err)
}
