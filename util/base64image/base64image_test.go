package base64image

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/black1552/go-utils/encoding/base64"
)

func makePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("生成 PNG 失败：%v", err)
	}
	return buffer.Bytes()
}

func makeJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{G: 255, A: 255})
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, img, nil); err != nil {
		t.Fatalf("生成 JPEG 失败：%v", err)
	}
	return buffer.Bytes()
}

func TestBase64ToImage(t *testing.T) {
	pngData := makePNG(t)
	encoded := base64.Encode(pngData)
	dir := t.TempDir()

	rawPath := filepath.Join(dir, "raw.png")
	if err := Base64ToImage(encoded, rawPath); err != nil {
		t.Fatalf("Base64ToImage() 返回错误：%v", err)
	}
	got, err := os.ReadFile(rawPath)
	if err != nil {
		t.Fatalf("读取输出文件失败：%v", err)
	}
	if !bytes.Equal(got, pngData) {
		t.Fatal("Base64ToImage() 写入的内容与原始图片不一致")
	}

	uriPath := filepath.Join(dir, "uri.png")
	dataURI := "data:image/png;base64," + encoded
	if err := Base64ToImage(dataURI, uriPath); err != nil {
		t.Fatalf("Base64ToImage(data URI) 返回错误：%v", err)
	}
	got, err = os.ReadFile(uriPath)
	if err != nil {
		t.Fatalf("读取 data URI 输出文件失败：%v", err)
	}
	if !bytes.Equal(got, pngData) {
		t.Fatal("data URI 写入的内容与原始图片不一致")
	}

	noPaddingPath := filepath.Join(dir, "no-padding.png")
	noPadding := strings.TrimRight(encoded, "=")
	if err := Base64ToImage(noPadding, noPaddingPath); err != nil {
		t.Fatalf("缺少填充的 Base64 应能解码，实际错误：%v", err)
	}
}

func TestBase64ToImageWithFormat(t *testing.T) {
	pngData := makePNG(t)
	jpegData := makeJPEG(t)
	dir := t.TempDir()

	jpegPath := filepath.Join(dir, "converted.jpg")
	if err := Base64ToImageWithFormat(base64.Encode(pngData), jpegPath, "JPEG"); err != nil {
		t.Fatalf("转换为 JPEG 失败：%v", err)
	}
	jpegOutput, err := os.ReadFile(jpegPath)
	if err != nil {
		t.Fatalf("读取 JPEG 文件失败：%v", err)
	}
	if len(jpegOutput) < 3 || !bytes.Equal(jpegOutput[:3], []byte{0xFF, 0xD8, 0xFF}) {
		t.Fatal("输出文件不是 JPEG 格式")
	}

	pngPath := filepath.Join(dir, "converted.png")
	if err := Base64ToImageWithFormat(base64.Encode(jpegData), pngPath, "png"); err != nil {
		t.Fatalf("转换为 PNG 失败：%v", err)
	}
	pngOutput, err := os.ReadFile(pngPath)
	if err != nil {
		t.Fatalf("读取 PNG 文件失败：%v", err)
	}
	if len(pngOutput) < 8 || !bytes.Equal(pngOutput[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}) {
		t.Fatal("输出文件不是 PNG 格式")
	}

	rawPath := filepath.Join(dir, "raw.bin")
	if err := Base64ToImageWithFormat(base64.Encode(pngData), rawPath, "gif"); err != nil {
		t.Fatalf("未知格式应直接写入原始数据，实际错误：%v", err)
	}
	rawOutput, err := os.ReadFile(rawPath)
	if err != nil {
		t.Fatalf("读取原始输出失败：%v", err)
	}
	if !bytes.Equal(rawOutput, pngData) {
		t.Fatal("未知格式写入的内容与原始数据不一致")
	}
}

func TestBase64ToImageInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "invalid.png")

	if err := Base64ToImage("", path); err == nil {
		t.Fatal("空 Base64 数据应返回错误")
	}
	if err := Base64ToImage("not base64!", path); err == nil {
		t.Fatal("非法 Base64 数据应返回错误")
	}
	if err := Base64ToImageWithFormat(base64.Encode([]byte("hello")), path, "png"); err == nil {
		t.Fatal("非图片数据转换为 PNG 应返回错误")
	}
}

func TestGetImageFormatFromBase64(t *testing.T) {
	pngData := makePNG(t)
	jpegData := makeJPEG(t)
	cases := map[string]string{
		"data:image/png;base64," + base64.Encode(pngData):   "png",
		"data:image/jpeg;base64," + base64.Encode(jpegData): "jpeg",
		base64.Encode(pngData):                              "png",
		base64.Encode(jpegData):                             "jpeg",
		"not base64!":                                       "unknown",
		"":                                                  "unknown",
	}
	for input, want := range cases {
		if got := GetImageFormatFromBase64(input); got != want {
			t.Errorf("GetImageFormatFromBase64(%q) = %q, want %q", input, got, want)
		}
	}
}
