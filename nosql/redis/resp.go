package redis

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// RedisError 表示 Redis 返回的错误回复（以 "-" 开头的响应）。
type RedisError string

// Error 实现 error 接口。
func (e RedisError) Error() string {
	return string(e)
}

// writeCommand 按 RESP2 协议写入一条命令。
func writeCommand(writer *bufio.Writer, command string, args []any) error {
	var buffer bytes.Buffer
	buffer.WriteString("*")
	buffer.WriteString(strconv.Itoa(len(args) + 1))
	buffer.WriteString("\r\n")
	writeBulkString(&buffer, command)
	for _, arg := range args {
		text, err := argToString(arg)
		if err != nil {
			return err
		}
		writeBulkString(&buffer, text)
	}
	_, err := writer.Write(buffer.Bytes())
	return err
}

// writeBulkString 写入一个 RESP 批量字符串。
func writeBulkString(buffer *bytes.Buffer, value string) {
	buffer.WriteString("$")
	buffer.WriteString(strconv.Itoa(len(value)))
	buffer.WriteString("\r\n")
	buffer.WriteString(value)
	buffer.WriteString("\r\n")
}

// argToString 把命令参数转换为字符串。
//
// string 与 []byte 原样使用；数字、布尔值直接格式化；struct/map/slice
// 等复杂类型使用 json.Marshal 序列化，与 GoFrame gredis 的行为一致。
func argToString(arg any) (string, error) {
	switch value := arg.(type) {
	case nil:
		return "", nil
	case string:
		return value, nil
	case []byte:
		return string(value), nil
	case bool:
		if value {
			return "1", nil
		}
		return "0", nil
	case int:
		return strconv.Itoa(value), nil
	case int8:
		return strconv.FormatInt(int64(value), 10), nil
	case int16:
		return strconv.FormatInt(int64(value), 10), nil
	case int32:
		return strconv.FormatInt(int64(value), 10), nil
	case int64:
		return strconv.FormatInt(value, 10), nil
	case uint:
		return strconv.FormatUint(uint64(value), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(value), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(value), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(value), 10), nil
	case uint64:
		return strconv.FormatUint(value, 10), nil
	case float32:
		return strconv.FormatFloat(float64(value), 'f', -1, 32), nil
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64), nil
	case time.Time:
		return value.Format(time.RFC3339), nil
	case fmt.Stringer:
		return value.String(), nil
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return "", fmt.Errorf("序列化 Redis 命令参数失败：%w", err)
		}
		return string(data), nil
	}
}

// readReply 读取一条 RESP2 回复。
func readReply(reader *bufio.Reader) (any, error) {
	line, err := readLine(reader)
	if err != nil {
		return nil, err
	}
	if len(line) == 0 {
		return nil, fmt.Errorf("Redis 返回了空响应")
	}

	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return nil, RedisError(line[1:])
	case ':':
		value, err := strconv.ParseInt(line[1:], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析 Redis 整数回复失败：%w", err)
		}
		return value, nil
	case '$':
		return readBulkString(reader, line[1:])
	case '*', '~', '>':
		return readArray(reader, line[1:])
	case '%':
		return readMap(reader, line[1:])
	case '_':
		return nil, nil
	case '#':
		return len(line) > 1 && (line[1] == 't' || line[1] == 'T'), nil
	case ',':
		value, err := strconv.ParseFloat(line[1:], 64)
		if err != nil {
			return nil, fmt.Errorf("解析 Redis 浮点回复失败：%w", err)
		}
		return value, nil
	case '(':
		return line[1:], nil
	case '=':
		value, err := readBulkString(reader, line[1:])
		if err != nil {
			return nil, err
		}
		if text, ok := value.(string); ok && len(text) >= 4 {
			return text[4:], nil
		}
		return value, nil
	default:
		return nil, fmt.Errorf("不支持的 Redis 回复类型：%q", line)
	}
}

// readMap 读取 RESP3 map 回复。
func readMap(reader *bufio.Reader, countText string) (any, error) {
	count, err := strconv.Atoi(countText)
	if err != nil {
		return nil, fmt.Errorf("解析 Redis map 长度失败：%w", err)
	}
	if count < 0 {
		return nil, nil
	}
	result := make(map[string]any, count)
	for i := 0; i < count; i++ {
		key, err := readReply(reader)
		if err != nil {
			return nil, err
		}
		value, err := readReply(reader)
		if err != nil {
			return nil, err
		}
		result[valueString(key)] = value
	}
	return result, nil
}

// readLine 读取一行并去掉 CRLF。
func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

// readBulkString 读取批量字符串。
func readBulkString(reader *bufio.Reader, lengthText string) (any, error) {
	length, err := strconv.Atoi(lengthText)
	if err != nil {
		return nil, fmt.Errorf("解析 Redis 批量字符串长度失败：%w", err)
	}
	if length < 0 {
		return nil, nil
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(reader, data); err != nil {
		return nil, err
	}
	if _, err := reader.Discard(2); err != nil {
		return nil, err
	}
	return string(data), nil
}

// readArray 读取数组。
func readArray(reader *bufio.Reader, countText string) (any, error) {
	count, err := strconv.Atoi(countText)
	if err != nil {
		return nil, fmt.Errorf("解析 Redis 数组长度失败：%w", err)
	}
	if count < 0 {
		return nil, nil
	}
	values := make([]any, 0, count)
	for i := 0; i < count; i++ {
		value, err := readReply(reader)
		if err != nil {
			if _, ok := err.(RedisError); ok {
				// 数组中的错误回复作为值返回，由调用方决定如何处理。
				values = append(values, err)
				continue
			}
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}
