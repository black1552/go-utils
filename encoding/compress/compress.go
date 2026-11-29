// Package compress 提供 gzip 压缩与解压工具。
package compress

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

// 本文件提供 gzip 压缩与解压工具函数，全部基于 Go 标准库的 compress/gzip 实现，
// 不依赖第三方库，对应 GoFrame encoding/gcompress 组件的核心能力。
//
// 压缩结果为标准 gzip 格式（头标识字节为 0x1f 0x8b），可直接与 gunzip 命令、
// 浏览器、HTTP 的 Content-Encoding: gzip 等互通。

// ---------- gzip 压缩 ----------

// Gzip 使用 gzip 算法压缩数据，压缩级别为 gzip.BestSpeed。
//
// 选择最快压缩级别是为了在日志、HTTP 响应等场景下以更小的 CPU 开销换取体积收益。
// 输入为 nil 或空切片时返回合法的 gzip 空数据流，而非 nil。
//
// 示例：
//
//	data, err := compress.Gzip([]byte("待压缩的内容"))
//	if err == nil {
//		fmt.Println(len(data)) // 压缩后的字节数
//	}
func Gzip(data []byte) ([]byte, error) {
	var buffer bytes.Buffer
	// BestSpeed 已满足多数场景，兼顾压缩速度与体积。
	writer, err := gzip.NewWriterLevel(&buffer, gzip.BestSpeed)
	if err != nil {
		return nil, fmt.Errorf("初始化 gzip 压缩器失败：%w", err)
	}
	if _, err := writer.Write(data); err != nil {
		// 写入失败时同样需要关闭 writer，避免资源泄漏。
		_ = writer.Close()
		return nil, fmt.Errorf("压缩 gzip 数据失败：%w", err)
	}
	// Close 会把缓冲区中的剩余数据和 gzip 尾部校验和写入输出，必须调用。
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("压缩 gzip 数据失败：%w", err)
	}
	return buffer.Bytes(), nil
}

// Gunzip 解压 gzip 格式的数据。
//
// 输入不是合法的 gzip 数据、数据被截断或校验和不匹配时返回错误，错误信息为中文。
//
// 示例：
//
//	data, err := compress.Gunzip(compressed) // 与 compress.Gzip 配对使用
func Gunzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("解压 gzip 数据失败：%w", err)
	}
	// 读取过程同样可能因为数据损坏而报错，因此也要检查并关闭 reader。
	raw, err := io.ReadAll(reader)
	if err != nil {
		_ = reader.Close()
		return nil, fmt.Errorf("解压 gzip 数据失败：%w", err)
	}
	if err := reader.Close(); err != nil {
		return nil, fmt.Errorf("解压 gzip 数据失败：%w", err)
	}
	return raw, nil
}
