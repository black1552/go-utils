// Package base64image 提供 Base64 图片数据处理工具。
//
// 支持带 data URI 前缀（如 data:image/png;base64,...）或纯 Base64 数据，
// 可以识别图片格式、把数据直接保存为图片，或按指定格式重新编码后保存。
// 实现仅依赖 Go 标准库与本项目的 encoding/base64、os/file 包。
//
// 示例：
//
//	err := base64image.Base64ToImage(dataURI, "avatar.png")
//	format := base64image.GetImageFormatFromBase64(dataURI) // "png"
package base64image

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"strings"

	"github.com/black1552/go-utils/encoding/base64"
	"github.com/black1552/go-utils/os/file"
)

// Base64ToImage 将 Base64 编码的图片数据解码后直接写入 outputPath。
//
// 支持带 data URI 前缀的字符串，也支持纯 Base64 数据；数据不会被重新
// 编码，写入的字节与解码结果完全一致，因此保留原始图片格式。
//
// 示例：
//
//	err := base64image.Base64ToImage(dataURI, "avatar.png")
func Base64ToImage(base64String, outputPath string) error {
	data, err := decodeImageData(base64String)
	if err != nil {
		return err
	}
	if err := file.WriteFile(outputPath, data); err != nil {
		return fmt.Errorf("保存图片文件 %q 失败：%w", outputPath, err)
	}
	return nil
}

// Base64ToImageWithFormat 将 Base64 图片数据解码，并按 format 指定的格式重新编码后保存。
//
// format 支持 jpeg、jpg、png（大小写不敏感）：jpeg/jpg 使用质量 90 编码；
// 其它取值直接把解码后的原始字节写入文件。图片无法解码或文件写入失败时返回错误。
//
// 示例：
//
//	err := base64image.Base64ToImageWithFormat(dataURI, "avatar.jpg", "jpeg")
//	err = base64image.Base64ToImageWithFormat(dataURI, "avatar.png", "png")
func Base64ToImageWithFormat(base64String, outputPath, format string) error {
	data, err := decodeImageData(base64String)
	if err != nil {
		return err
	}

	switch strings.ToLower(strings.TrimSpace(format)) {
	case "jpeg", "jpg":
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("解码图片失败：%w", err)
		}
		output, err := file.Create(outputPath)
		if err != nil {
			return fmt.Errorf("创建图片文件 %q 失败：%w", outputPath, err)
		}
		if err := jpeg.Encode(output, img, &jpeg.Options{Quality: 90}); err != nil {
			_ = output.Close()
			return fmt.Errorf("编码 JPEG 图片失败：%w", err)
		}
		if err := output.Close(); err != nil {
			return fmt.Errorf("关闭图片文件 %q 失败：%w", outputPath, err)
		}
	case "png":
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("解码图片失败：%w", err)
		}
		output, err := file.Create(outputPath)
		if err != nil {
			return fmt.Errorf("创建图片文件 %q 失败：%w", outputPath, err)
		}
		if err := png.Encode(output, img); err != nil {
			_ = output.Close()
			return fmt.Errorf("编码 PNG 图片失败：%w", err)
		}
		if err := output.Close(); err != nil {
			return fmt.Errorf("关闭图片文件 %q 失败：%w", outputPath, err)
		}
	default:
		if err := file.WriteFile(outputPath, data); err != nil {
			return fmt.Errorf("保存图片文件 %q 失败：%w", outputPath, err)
		}
	}

	return nil
}

// GetImageFormatFromBase64 从 Base64 图片数据中识别图片格式。
//
// 优先解析 data URI 的媒体类型（如 data:image/png;base64,... 返回 "png"）；
// 没有 data URI 前缀时，会解码数据并通过文件头识别 png、jpeg、gif、bmp、
// webp；无法识别时返回 "unknown"。
//
// 示例：
//
//	format := base64image.GetImageFormatFromBase64(dataURI) // "png"
//	format = base64image.GetImageFormatFromBase64(rawBase64) // "jpeg"
func GetImageFormatFromBase64(base64String string) string {
	trimmed := strings.TrimSpace(base64String)
	if strings.HasPrefix(strings.ToLower(trimmed), "data:image/") {
		header := strings.SplitN(trimmed, ",", 2)[0]
		mediaType := strings.TrimPrefix(strings.ToLower(header), "data:")
		format := strings.TrimPrefix(strings.SplitN(mediaType, ";", 2)[0], "image/")
		if format != "" {
			return format
		}
	}

	data, err := decodeImageData(trimmed)
	if err != nil {
		return "unknown"
	}
	return detectImageFormat(data)
}

// decodeImageData 去掉 data URI 前缀并解码 Base64 数据。
//
// 同时兼容带填充、缺少填充以及 URL-safe 的 Base64 编码。
func decodeImageData(base64String string) ([]byte, error) {
	payload := strings.TrimSpace(base64String)
	if index := strings.Index(payload, ","); index >= 0 {
		payload = strings.TrimSpace(payload[index+1:])
	}
	if payload == "" {
		return nil, fmt.Errorf("Base64 数据不能为空")
	}

	if data, err := base64.Decode(payload); err == nil {
		return data, nil
	}

	if remainder := len(payload) % 4; remainder != 0 {
		payload += strings.Repeat("=", 4-remainder)
	}
	if data, err := base64.Decode(payload); err == nil {
		return data, nil
	}
	if data, err := base64.URLDecode(payload); err == nil {
		return data, nil
	}

	_, err := base64.Decode(payload)
	return nil, fmt.Errorf("解码 Base64 数据失败：%w", err)
}

// detectImageFormat 根据文件头识别图片格式。
func detectImageFormat(data []byte) string {
	switch {
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "png"
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "jpeg"
	case len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		return "gif"
	case len(data) >= 2 && data[0] == 'B' && data[1] == 'M':
		return "bmp"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "webp"
	default:
		return "unknown"
	}
}
