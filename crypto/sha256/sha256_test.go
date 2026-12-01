package sha256

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const (
	emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	helloSHA256 = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
)

type stringer struct{}

func (stringer) String() string { return "hello" }

func TestEncryptString(t *testing.T) {
	cases := map[string]string{
		"":       emptySHA256,
		"hello":  helloSHA256,
		"123456": "8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92",
	}
	for input, want := range cases {
		if got := EncryptString(input); got != want {
			t.Errorf("EncryptString(%q) = %q, want %q", input, got, want)
		}
		if got := EncryptBytes([]byte(input)); got != want {
			t.Errorf("EncryptBytes(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAnyValue(t *testing.T) {
	if got, want := Encrypt(12345), EncryptString("12345"); got != want {
		t.Fatalf("Encrypt(12345) = %q, want %q", got, want)
	}
	if got := Encrypt(nil); got != emptySHA256 {
		t.Fatalf("Encrypt(nil) = %q, want %q", got, emptySHA256)
	}
	if got := Encrypt(stringer{}); got != helloSHA256 {
		t.Fatalf("Encrypt(Stringer) = %q, want %q", got, helloSHA256)
	}
	if got, want := Encrypt([]byte("hello")), helloSHA256; got != want {
		t.Fatalf("Encrypt([]byte) = %q, want %q", got, want)
	}
}

func TestEncryptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	sum, err := EncryptFile(path)
	if err != nil {
		t.Fatalf("EncryptFile() 返回错误：%v", err)
	}
	if sum != helloSHA256 {
		t.Fatalf("EncryptFile() = %q, want %q", sum, helloSHA256)
	}
}

func TestEncryptFileError(t *testing.T) {
	sum, err := EncryptFile(filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil {
		t.Fatal("读取不存在的文件应返回错误")
	}
	if sum != "" {
		t.Fatalf("出错时返回 %q, want 空字符串", sum)
	}
}

func TestEncryptStringMatchesFmt(t *testing.T) {
	if got, want := Encrypt(fmt.Sprint(42)), EncryptString("42"); got != want {
		t.Fatalf("Encrypt(fmt.Sprint(42)) = %q, want %q", got, want)
	}
}
