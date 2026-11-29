package hash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashMD5(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"hello", "5d41402abc4b2a76b9719d911017c592"},
		{"", "d41d8cd98f00b204e9800998ecf8427e"},
		{"你好", "7eca689f0d3389d9dea66ae112e5cfd7"},
	}
	for _, c := range cases {
		if got := MD5(c.input); got != c.want {
			t.Errorf("MD5(%q) = %q，期望 %q", c.input, got, c.want)
		}
	}
}

func TestHashSHA1(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"hello", "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d"},
		{"", "da39a3ee5e6b4b0d3255bfef95601890afd80709"},
	}
	for _, c := range cases {
		if got := SHA1(c.input); got != c.want {
			t.Errorf("SHA1(%q) = %q，期望 %q", c.input, got, c.want)
		}
	}
}

func TestHashSHA256(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"hello", "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"},
		{"", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
	}
	for _, c := range cases {
		if got := SHA256(c.input); got != c.want {
			t.Errorf("SHA256(%q) = %q，期望 %q", c.input, got, c.want)
		}
	}
}

func TestHashCRC32(t *testing.T) {
	// "hello" 的 IEEE CRC32 标准值为 0x3610A686，即 907060870，
	// 与 GoFrame gcrc32.Encrypt 的实现（crc32.ChecksumIEEE）保持一致。
	if got := CRC32("hello"); got != 907060870 {
		t.Errorf("CRC32(%q) = %d，期望 %d", "hello", got, 907060870)
	}
	if got := CRC32(""); got != 0 {
		t.Errorf("CRC32(\"\") = %d，期望 0", got)
	}
}

func TestHashFile(t *testing.T) {
	const content = "hello"
	path := filepath.Join(t.TempDir(), "hash.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	md5Sum, err := FileMD5(path)
	if err != nil {
		t.Fatalf("FileMD5 失败：%v", err)
	}
	if want := MD5(content); md5Sum != want {
		t.Errorf("FileMD5 = %q，期望 %q", md5Sum, want)
	}

	sha256Sum, err := FileSHA256(path)
	if err != nil {
		t.Fatalf("FileSHA256 失败：%v", err)
	}
	if want := SHA256(content); sha256Sum != want {
		t.Errorf("FileSHA256 = %q，期望 %q", sha256Sum, want)
	}
}

func TestHashFileNotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-exist.txt")
	if _, err := FileMD5(path); err == nil {
		t.Error("FileMD5 对不存在的文件应返回错误")
	} else if !strings.Contains(err.Error(), "读取文件") {
		t.Errorf("FileMD5 错误信息缺少中文提示：%v", err)
	}

	if _, err := FileSHA256(path); err == nil {
		t.Error("FileSHA256 对不存在的文件应返回错误")
	} else if !strings.Contains(err.Error(), "读取文件") {
		t.Errorf("FileSHA256 错误信息缺少中文提示：%v", err)
	}
}

func TestHashBytes(t *testing.T) {
	data := []byte("hello")
	if got, want := BytesMD5(data), MD5(string(data)); got != want {
		t.Errorf("BytesMD5 = %q，期望与 MD5 一致为 %q", got, want)
	}
	if got, want := BytesSHA256(data), SHA256(string(data)); got != want {
		t.Errorf("BytesSHA256 = %q，期望与 SHA256 一致为 %q", got, want)
	}
}
