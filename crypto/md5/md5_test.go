package md5

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	emptyMD5  = "d41d8cd98f00b204e9800998ecf8427e"
	helloMD5  = "5d41402abc4b2a76b9719d911017c592"
	numberMD5 = "a1d0c6e83f027327d8461063f4ac58a6"
)

func TestLowerAndUpper(t *testing.T) {
	cases := map[string]string{
		"":       emptyMD5,
		"hello":  helloMD5,
		"123456": "e10adc3949ba59abbe56e057f20f883e",
	}
	for input, want := range cases {
		if got := New(input).Lower(); got != want {
			t.Errorf("New(%q).Lower() = %q, want %q", input, got, want)
		}
		if got := New(input).Upper(); got != strings.ToUpper(want) {
			t.Errorf("New(%q).Upper() = %q, want %q", input, got, strings.ToUpper(want))
		}
	}
}

func TestAnyValue(t *testing.T) {
	if got, want := New(12345).Lower(), New("12345").Lower(); got != want {
		t.Fatalf("New(12345) = %q, want %q", got, want)
	}
	if got, want := Encrypt(42), New(fmt.Sprint(42)).Lower(); got != want {
		t.Fatalf("Encrypt(42) = %q, want %q", got, want)
	}
}

func TestStringAndBytesChain(t *testing.T) {
	m := New("abc")
	if got := m.String("hello").Lower(); got != helloMD5 {
		t.Fatalf("String(hello).Lower() = %q, want %q", got, helloMD5)
	}
	if got := m.Bytes([]byte("hello")).Upper(); got != strings.ToUpper(helloMD5) {
		t.Fatalf("Bytes(hello).Upper() = %q, want %q", got, strings.ToUpper(helloMD5))
	}
	if err := m.Err(); err != nil {
		t.Fatalf("Err() = %v, want nil", err)
	}
}

func TestFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	m := New(nil).File(path)
	if got := m.Lower(); got != helloMD5 {
		t.Fatalf("File().Lower() = %q, want %q", got, helloMD5)
	}
	if got := m.Upper(); got != strings.ToUpper(helloMD5) {
		t.Fatalf("File().Upper() = %q, want %q", got, strings.ToUpper(helloMD5))
	}
	if err := m.Err(); err != nil {
		t.Fatalf("File().Err() = %v, want nil", err)
	}
}

func TestFileError(t *testing.T) {
	m := New(nil).File(filepath.Join(t.TempDir(), "missing.txt"))
	if m.Err() == nil {
		t.Fatal("读取不存在的文件应返回错误")
	}
	if got := m.Lower(); got != "" {
		t.Fatalf("出错时 Lower() = %q, want 空字符串", got)
	}
	if got := m.Upper(); got != "" {
		t.Fatalf("出错时 Upper() = %q, want 空字符串", got)
	}
}

func TestNilReceiver(t *testing.T) {
	var m *MD5
	if got := m.Lower(); got != "" {
		t.Fatalf("nil.Lower() = %q, want 空字符串", got)
	}
	if got := m.Upper(); got != "" {
		t.Fatalf("nil.Upper() = %q, want 空字符串", got)
	}
	if err := m.Err(); err != nil {
		t.Fatalf("nil.Err() = %v, want nil", err)
	}
	if got := m.String("hello"); got != nil {
		t.Fatalf("nil.String() = %v, want nil", got)
	}
}

func TestEncryptConvenience(t *testing.T) {
	if got := Encrypt("hello"); got != helloMD5 {
		t.Fatalf("Encrypt(hello) = %q, want %q", got, helloMD5)
	}
	if got := Encrypt(0); got != New("0").Lower() {
		t.Fatalf("Encrypt(0) = %q, want %q", got, New("0").Lower())
	}

	path := filepath.Join(t.TempDir(), "number.txt")
	if err := os.WriteFile(path, []byte("42"), 0o644); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}
	sum, err := EncryptFile(path)
	if err != nil {
		t.Fatalf("EncryptFile() 返回错误：%v", err)
	}
	if sum != numberMD5 {
		t.Fatalf("EncryptFile() = %q, want %q", sum, numberMD5)
	}
}
