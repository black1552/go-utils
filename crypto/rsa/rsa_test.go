package rsa_test

import (
	"bytes"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
	"unicode"

	ownrsa "github.com/black1552/go-utils/crypto/rsa"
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

// mustGenerateKey 生成指定位数的 RSA 私钥，失败时终止测试。
func mustGenerateKey(t *testing.T, bits int) *rsa.PrivateKey {
	t.Helper()
	key, err := ownrsa.GenerateKey(bits)
	if err != nil {
		t.Fatalf("GenerateKey(%d) 失败：%v", bits, err)
	}
	return key
}

func TestGenerateKey(t *testing.T) {
	key := mustGenerateKey(t, 1024)
	if key.N.BitLen() != 1024 {
		t.Errorf("生成密钥位数为 %d，期望 1024", key.N.BitLen())
	}
	if err := key.Validate(); err != nil {
		t.Fatalf("生成的 RSA 私钥校验失败：%v", err)
	}

	other := mustGenerateKey(t, 1024)
	if key.N.Cmp(other.N) == 0 {
		t.Error("两次生成的 RSA 密钥模数相同，随机性异常")
	}

	for _, bits := range []int{-1024, -1, 0, 1, 256, 512, 1023} {
		_, err := ownrsa.GenerateKey(bits)
		assertChineseError(t, err)
	}
}

func TestEncryptOAEPRoundTrip(t *testing.T) {
	key := mustGenerateKey(t, 1024)
	publicKey := &key.PublicKey

	// 1024 位密钥配合 SHA-256 的 OAEP，单次最多加密 62 字节。
	maxLen := publicKey.Size() - 2*sha256.Size - 2
	if maxLen != 62 {
		t.Fatalf("1024 位密钥的 OAEP 最大明文长度 = %d，期望 62", maxLen)
	}

	plaintexts := [][]byte{
		nil,
		{},
		[]byte("hello"),
		[]byte("你好，世界"),
		[]byte("emoji 😀"),
		bytes.Repeat([]byte("A"), maxLen),
		bytes.Repeat([]byte{0x00, 0xff, 0x7f, 0x80}, 15),
	}
	for _, plaintext := range plaintexts {
		ciphertext, err := ownrsa.EncryptOAEP(plaintext, publicKey)
		if err != nil {
			t.Fatalf("EncryptOAEP(%q) 失败：%v", plaintext, err)
		}
		if len(ciphertext) != key.Size() {
			t.Errorf("密文长度 = %d，期望密钥字节数 %d", len(ciphertext), key.Size())
		}

		second, err := ownrsa.EncryptOAEP(plaintext, publicKey)
		if err != nil {
			t.Fatalf("EncryptOAEP(%q) 失败：%v", plaintext, err)
		}
		if bytes.Equal(ciphertext, second) {
			t.Errorf("对 %q 的两次 OAEP 加密结果相同，随机填充异常", plaintext)
		}

		got, err := ownrsa.DecryptOAEP(ciphertext, key)
		if err != nil {
			t.Fatalf("DecryptOAEP 失败：%v", err)
		}
		if !bytes.Equal(got, plaintext) {
			t.Errorf("OAEP 往返结果 = %q，期望 %q", got, plaintext)
		}
	}

	// 超出长度限制的明文必须报错。
	_, err := ownrsa.EncryptOAEP(bytes.Repeat([]byte("B"), maxLen+1), publicKey)
	assertChineseError(t, err)
	if !strings.Contains(err.Error(), "过长") {
		t.Errorf("超长明文的错误信息未提示明文过长：%v", err)
	}

	ciphertext, err := ownrsa.EncryptOAEP([]byte("hello"), publicKey)
	if err != nil {
		t.Fatalf("EncryptOAEP 失败：%v", err)
	}

	// 加解密的错误分支。
	_, err = ownrsa.EncryptOAEP([]byte("hello"), nil)
	assertChineseError(t, err)
	_, err = ownrsa.DecryptOAEP(ciphertext, nil)
	assertChineseError(t, err)

	for _, badCiphertext := range [][]byte{
		nil,
		{},
		ciphertext[:len(ciphertext)-1],
		append(bytes.Clone(ciphertext), 0x00),
	} {
		_, err := ownrsa.DecryptOAEP(badCiphertext, key)
		assertChineseError(t, err)
	}

	tampered := bytes.Clone(ciphertext)
	tampered[len(tampered)-1] ^= 0x01
	_, err = ownrsa.DecryptOAEP(tampered, key)
	assertChineseError(t, err)

	wrongKey := mustGenerateKey(t, 1024)
	_, err = ownrsa.DecryptOAEP(ciphertext, wrongKey)
	assertChineseError(t, err)
}

func TestEncryptStringRoundTrip(t *testing.T) {
	key := mustGenerateKey(t, 1024)
	publicKey := &key.PublicKey

	plaintexts := []string{
		"",
		"hello",
		"你好，世界",
		"emoji 😀 与符号 &%",
		strings.Repeat("RSA 字符串测试", 3),
	}
	for _, plaintext := range plaintexts {
		ciphertext, err := ownrsa.EncryptString(plaintext, publicKey)
		if err != nil {
			t.Fatalf("EncryptString(%q) 失败：%v", plaintext, err)
		}
		raw, err := base64.StdEncoding.DecodeString(ciphertext)
		if err != nil {
			t.Fatalf("EncryptString(%q) 返回值不是标准 Base64：%v", plaintext, err)
		}
		if len(raw) != key.Size() {
			t.Errorf("字符串密文解码后长度 = %d，期望 %d", len(raw), key.Size())
		}

		got, err := ownrsa.DecryptString(ciphertext, key)
		if err != nil {
			t.Fatalf("DecryptString 失败：%v", err)
		}
		if got != plaintext {
			t.Errorf("字符串往返结果 = %q，期望 %q", got, plaintext)
		}
	}

	first, err := ownrsa.EncryptString("hello", publicKey)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	second, err := ownrsa.EncryptString("hello", publicKey)
	if err != nil {
		t.Fatalf("EncryptString 失败：%v", err)
	}
	if first == second {
		t.Error("字符串 OAEP 加密未使用随机填充，两次密文相同")
	}

	// 解密字符串的错误分支。
	for _, ciphertext := range []string{"", "not base64!", "a", "%%%%", "你好"} {
		_, err := ownrsa.DecryptString(ciphertext, key)
		assertChineseError(t, err)
	}
	_, err = ownrsa.DecryptString(first, nil)
	assertChineseError(t, err)

	wrongKey := mustGenerateKey(t, 1024)
	_, err = ownrsa.DecryptString(first, wrongKey)
	assertChineseError(t, err)
}

func TestPEMRoundTrip(t *testing.T) {
	key := mustGenerateKey(t, 1024)

	privatePEM, err := ownrsa.EncodePrivateKeyPEM(key)
	if err != nil {
		t.Fatalf("EncodePrivateKeyPEM 失败：%v", err)
	}
	block, _ := pem.Decode(privatePEM)
	if block == nil {
		t.Fatal("私钥 PEM 解码失败")
	}
	if block.Type != "RSA PRIVATE KEY" {
		t.Errorf("私钥 PEM 类型 = %q，期望 %q", block.Type, "RSA PRIVATE KEY")
	}
	parsedPrivate, err := ownrsa.ParsePrivateKeyPEM(privatePEM)
	if err != nil {
		t.Fatalf("ParsePrivateKeyPEM 失败：%v", err)
	}
	if parsedPrivate.N.Cmp(key.N) != 0 || parsedPrivate.E != key.E || parsedPrivate.D.Cmp(key.D) != 0 {
		t.Error("私钥 PEM 编解码往返后密钥参数不一致")
	}
	if err := parsedPrivate.Validate(); err != nil {
		t.Errorf("解析得到的私钥校验失败：%v", err)
	}

	publicPEM, err := ownrsa.EncodePublicKeyPEM(&key.PublicKey)
	if err != nil {
		t.Fatalf("EncodePublicKeyPEM 失败：%v", err)
	}
	block, _ = pem.Decode(publicPEM)
	if block == nil {
		t.Fatal("公钥 PEM 解码失败")
	}
	if block.Type != "PUBLIC KEY" {
		t.Errorf("公钥 PEM 类型 = %q，期望 %q", block.Type, "PUBLIC KEY")
	}
	parsedPublic, err := ownrsa.ParsePublicKeyPEM(publicPEM)
	if err != nil {
		t.Fatalf("ParsePublicKeyPEM 失败：%v", err)
	}
	if parsedPublic.N.Cmp(key.N) != 0 || parsedPublic.E != key.E {
		t.Error("公钥 PEM 编解码往返后密钥参数不一致")
	}

	// 用解析出的 PEM 密钥完成一次加解密。
	plaintext := []byte("PEM 往返中文测试")
	ciphertext, err := ownrsa.EncryptOAEP(plaintext, parsedPublic)
	if err != nil {
		t.Fatalf("使用解析后的公钥加密失败：%v", err)
	}
	got, err := ownrsa.DecryptOAEP(ciphertext, parsedPrivate)
	if err != nil {
		t.Fatalf("使用解析后的私钥解密失败：%v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Errorf("PEM 往返加解密结果 = %q，期望 %q", got, plaintext)
	}

	// 私钥与公钥的 PEM 不应混淆解析。
	if _, err := ownrsa.ParsePrivateKeyPEM(publicPEM); err == nil {
		t.Error("将公钥 PEM 当作私钥解析应返回错误")
	}
	if _, err := ownrsa.ParsePublicKeyPEM(privatePEM); err == nil {
		t.Error("将私钥 PEM 当作公钥解析应返回错误")
	}
}

func TestParsePEMErrors(t *testing.T) {
	_, err := ownrsa.EncodePrivateKeyPEM(nil)
	assertChineseError(t, err)
	_, err = ownrsa.EncodePublicKeyPEM(nil)
	assertChineseError(t, err)

	for _, data := range [][]byte{
		nil,
		{},
		[]byte("not a pem"),
		[]byte("-----BEGIN RSA PRIVATE KEY-----\n!!!!\n-----END RSA PRIVATE KEY-----\n"),
		[]byte("-----BEGIN RSA PRIVATE KEY-----\nAAAA\n-----END RSA PRIVATE KEY-----\n"),
	} {
		_, err := ownrsa.ParsePrivateKeyPEM(data)
		assertChineseError(t, err)
		_, err = ownrsa.ParsePublicKeyPEM(data)
		assertChineseError(t, err)
	}

	// 类型正确但内容不是有效 DER 的 PEM。
	garbagePEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: []byte("garbage der bytes"),
	})
	_, err = ownrsa.ParsePrivateKeyPEM(garbagePEM)
	assertChineseError(t, err)
	_, err = ownrsa.ParsePublicKeyPEM(garbagePEM)
	assertChineseError(t, err)
}
