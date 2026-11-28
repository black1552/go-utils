package sha512_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/black1552/go-utils/crypto/sha512"
)

const helloSHA512 = "9b71d224bd62f3785d96d46ad3ea3d73319bfbc2890caadae2dff72519673ca72323c3d99ba5c11d7c7acc6e14b8c5da0c4663475c2e5c3adef46f73bcdec043"

func TestHashSHA512(t *testing.T) {
	got := sha512.HashSHA512("hello")
	if got != helloSHA512 {
		t.Errorf("HashSHA512(\"hello\") = %q，期望 %q", got, helloSHA512)
	}
	if len(got) != 128 {
		t.Errorf("HashSHA512 结果长度为 %d，期望 128 个十六进制字符", len(got))
	}

	const emptySHA512 = "cf83e1357eefb8bdf1542850d66d8007d620e4050b5715dc83f4a921d36ce9ce47d0d13c5d85f2b0ff8318d2877eec2f63b931bd47417a81a538327af927da3e"
	if got := sha512.HashSHA512(""); got != emptySHA512 {
		t.Errorf("HashSHA512(\"\") = %q，期望 %q", got, emptySHA512)
	}

	// 中文输入使用与字节版本的一致性校验。
	if got, want := sha512.HashSHA512("你好，世界"), sha512.HashBytesSHA512([]byte("你好，世界")); got != want {
		t.Errorf("HashSHA512 对中文输入 = %q，字节版本 = %q", got, want)
	}
}

func TestHashBytesSHA512(t *testing.T) {
	cases := [][]byte{
		[]byte("hello"),
		[]byte("你好，世界"),
		{},
		{0x00, 0xff, 0x01, 0x80},
	}
	for _, data := range cases {
		got := sha512.HashBytesSHA512(data)
		want := sha512.HashSHA512(string(data))
		if got != want {
			t.Errorf("HashBytesSHA512(%q) = %q，期望 %q", data, got, want)
		}
	}

	if got := sha512.HashBytesSHA512([]byte("hello")); got != helloSHA512 {
		t.Errorf("HashBytesSHA512(\"hello\") = %q，期望 %q", got, helloSHA512)
	}

	// 结果必须为小写十六进制。
	sum := sha512.HashSHA512("lowercase-check")
	for _, r := range sum {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			t.Fatalf("摘要包含非小写十六进制字符 %q：%s", r, sum)
		}
	}
}

func TestHashFileSHA512(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	got, err := sha512.HashFileSHA512(path)
	if err != nil {
		t.Fatalf("HashFileSHA512 失败：%v", err)
	}
	if got != helloSHA512 {
		t.Errorf("文件摘要 = %q，期望 %q", got, helloSHA512)
	}
	if want := sha512.HashSHA512("hello"); got != want {
		t.Errorf("文件摘要 = %q，与字符串摘要 %q 不一致", got, want)
	}

	// 空文件与空字符串摘要一致。
	emptyPath := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatalf("写入空测试文件失败：%v", err)
	}
	emptySum, err := sha512.HashFileSHA512(emptyPath)
	if err != nil {
		t.Fatalf("HashFileSHA512 处理空文件失败：%v", err)
	}
	if emptySum != sha512.HashSHA512("") {
		t.Errorf("空文件摘要 = %q，期望空字符串摘要 %q", emptySum, sha512.HashSHA512(""))
	}
}

func TestHashFileSHA512NotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-exist.txt")
	_, err := sha512.HashFileSHA512(path)
	if err == nil {
		t.Fatal("读取不存在的文件应返回错误")
	}
	if !strings.Contains(err.Error(), "读取文件") {
		t.Errorf("错误信息 = %q，期望包含中文提示“读取文件”", err)
	}
	hasChinese := false
	for _, r := range err.Error() {
		if unicode.Is(unicode.Han, r) {
			hasChinese = true
			break
		}
	}
	if !hasChinese {
		t.Errorf("错误信息中不含中文：%v", err)
	}
}
