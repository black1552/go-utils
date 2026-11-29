package compress

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompressGzipRoundtrip(t *testing.T) {
	cases := [][]byte{
		[]byte("hello gzip"),
		[]byte(strings.Repeat("重复内容 compression test ", 100)),
		[]byte("中文内容需要正确往返，包括标点符号：，。！？"),
	}
	for _, data := range cases {
		compressed, err := Gzip(data)
		if err != nil {
			t.Fatalf("Gzip 失败: %v", err)
		}
		if len(compressed) < 2 || compressed[0] != 0x1f || compressed[1] != 0x8b {
			t.Fatalf("Gzip 结果不是标准 gzip 头: % x", compressed[:min(2, len(compressed))])
		}
		raw, err := Gunzip(compressed)
		if err != nil {
			t.Fatalf("Gunzip 失败: %v", err)
		}
		if !bytes.Equal(raw, data) {
			t.Errorf("压缩往返结果不一致，长度 %d，期望 %d", len(raw), len(data))
		}
	}

	// 重复内容应被压缩得更小。
	repeat := []byte(strings.Repeat("a", 4096))
	compressed, err := Gzip(repeat)
	if err != nil {
		t.Fatalf("Gzip 失败: %v", err)
	}
	if len(compressed) >= len(repeat) {
		t.Errorf("重复内容压缩后长度 %d，应小于原始长度 %d", len(compressed), len(repeat))
	}
}

func TestGzipEmpty(t *testing.T) {
	for _, data := range [][]byte{nil, {}} {
		compressed, err := Gzip(data)
		if err != nil {
			t.Fatalf("Gzip 空数据失败: %v", err)
		}
		if len(compressed) == 0 {
			t.Fatal("Gzip 空数据应返回合法的 gzip 流，而不是空切片")
		}
		raw, err := Gunzip(compressed)
		if err != nil {
			t.Fatalf("Gunzip 空数据失败: %v", err)
		}
		if len(raw) != 0 {
			t.Errorf("空数据解压后长度 = %d，期望 0", len(raw))
		}
	}
}

func TestGzipInvalid(t *testing.T) {
	// 完全不是 gzip 数据。
	if _, err := Gunzip([]byte("这不是 gzip 数据")); err == nil {
		t.Error("Gunzip 非 gzip 数据应返回错误")
	} else if !strings.Contains(err.Error(), "解压 gzip 数据失败") {
		t.Errorf("Gunzip 错误信息应为中文提示，实际为 %v", err)
	}

	// 空输入同样应报错。
	if _, err := Gunzip(nil); err == nil {
		t.Error("Gunzip 空输入应返回错误")
	}

	// 合法 gzip 数据被截断后应报错。
	compressed, err := Gzip([]byte(strings.Repeat("truncate me ", 50)))
	if err != nil {
		t.Fatalf("Gzip 失败: %v", err)
	}
	if _, err := Gunzip(compressed[:len(compressed)/2]); err == nil {
		t.Error("Gunzip 截断数据应返回错误")
	}

	// 仅保留 gzip 头的输入应报错。
	if _, err := Gunzip(compressed[:2]); err == nil {
		t.Error("Gunzip 仅含 gzip 头的数据应返回错误")
	}
}
