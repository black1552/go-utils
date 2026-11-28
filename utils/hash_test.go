package utils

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
		if got := HashMD5(c.input); got != c.want {
			t.Errorf("HashMD5(%q) = %q，期望 %q", c.input, got, c.want)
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
		if got := HashSHA1(c.input); got != c.want {
			t.Errorf("HashSHA1(%q) = %q，期望 %q", c.input, got, c.want)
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
		if got := HashSHA256(c.input); got != c.want {
			t.Errorf("HashSHA256(%q) = %q，期望 %q", c.input, got, c.want)
		}
	}
}

func TestHashCRC32(t *testing.T) {
	// "hello" 的 IEEE CRC32 标准值为 0x3610A686，即 907060870，
	// 与 GoFrame gcrc32.Encrypt 的实现（crc32.ChecksumIEEE）保持一致。
	if got := HashCRC32("hello"); got != 907060870 {
		t.Errorf("HashCRC32(%q) = %d，期望 %d", "hello", got, 907060870)
	}
	if got := HashCRC32(""); got != 0 {
		t.Errorf("HashCRC32(\"\") = %d，期望 0", got)
	}
}

func TestHashFile(t *testing.T) {
	const content = "hello"
	path := filepath.Join(t.TempDir(), "hash.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	md5Sum, err := HashFileMD5(path)
	if err != nil {
		t.Fatalf("HashFileMD5 失败：%v", err)
	}
	if want := HashMD5(content); md5Sum != want {
		t.Errorf("HashFileMD5 = %q，期望 %q", md5Sum, want)
	}

	sha256Sum, err := HashFileSHA256(path)
	if err != nil {
		t.Fatalf("HashFileSHA256 失败：%v", err)
	}
	if want := HashSHA256(content); sha256Sum != want {
		t.Errorf("HashFileSHA256 = %q，期望 %q", sha256Sum, want)
	}
}

func TestHashFileNotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-exist.txt")
	if _, err := HashFileMD5(path); err == nil {
		t.Error("HashFileMD5 对不存在的文件应返回错误")
	} else if !strings.Contains(err.Error(), "读取文件") {
		t.Errorf("HashFileMD5 错误信息缺少中文提示：%v", err)
	}

	if _, err := HashFileSHA256(path); err == nil {
		t.Error("HashFileSHA256 对不存在的文件应返回错误")
	} else if !strings.Contains(err.Error(), "读取文件") {
		t.Errorf("HashFileSHA256 错误信息缺少中文提示：%v", err)
	}
}

func TestHashBytes(t *testing.T) {
	data := []byte("hello")
	if got, want := HashBytesMD5(data), HashMD5(string(data)); got != want {
		t.Errorf("HashBytesMD5 = %q，期望与 HashMD5 一致为 %q", got, want)
	}
	if got, want := HashBytesSHA256(data), HashSHA256(string(data)); got != want {
		t.Errorf("HashBytesSHA256 = %q，期望与 HashSHA256 一致为 %q", got, want)
	}
}
