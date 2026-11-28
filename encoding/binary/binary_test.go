package binary_test

import (
	"bytes"
	"math"
	"testing"

	"github.com/black1552/go-utils/encoding/binary"
)

// TestEncodeInt64RoundTrip 验证 int64 编解码往返一致。
func TestEncodeInt64RoundTrip(t *testing.T) {
	values := []int64{0, 1, -1, 127, -128, math.MaxInt64, math.MinInt64, 1234567890123}
	for _, v := range values {
		b := binary.EncodeInt64(v)
		if len(b) != 8 {
			t.Fatalf("EncodeInt64(%d) 长度 = %d，期望 8", v, len(b))
		}
		if got := binary.DecodeInt64(b); got != v {
			t.Errorf("DecodeInt64(EncodeInt64(%d)) = %d", v, got)
		}
	}
}

// TestEncodeUint64RoundTrip 验证 uint64 编解码往返一致。
func TestEncodeUint64RoundTrip(t *testing.T) {
	values := []uint64{0, 1, math.MaxUint64, 0x0102030405060708}
	for _, v := range values {
		b := binary.EncodeUint64(v)
		if len(b) != 8 {
			t.Fatalf("EncodeUint64(%d) 长度 = %d，期望 8", v, len(b))
		}
		if got := binary.DecodeUint64(b); got != v {
			t.Errorf("DecodeUint64(EncodeUint64(%d)) = %d", v, got)
		}
	}
}

// TestEncodeInt32RoundTrip 验证 int32 编解码往返一致，含负数补码。
func TestEncodeInt32RoundTrip(t *testing.T) {
	values := []int32{0, 1, -1, 255, -256, math.MaxInt32, math.MinInt32}
	for _, v := range values {
		b := binary.EncodeInt32(v)
		if len(b) != 4 {
			t.Fatalf("EncodeInt32(%d) 长度 = %d，期望 4", v, len(b))
		}
		if got := binary.DecodeInt32(b); got != v {
			t.Errorf("DecodeInt32(EncodeInt32(%d)) = %d", v, got)
		}
	}
}

// TestEncodeFloat64RoundTrip 验证 float64 编解码往返一致。
func TestEncodeFloat64RoundTrip(t *testing.T) {
	values := []float64{0, 1.5, -3.25, math.MaxFloat64, math.SmallestNonzeroFloat64}
	for _, v := range values {
		b := binary.EncodeFloat64(v)
		if len(b) != 8 {
			t.Fatalf("EncodeFloat64(%v) 长度 = %d，期望 8", v, len(b))
		}
		if got := binary.DecodeFloat64(b); got != v {
			t.Errorf("DecodeFloat64(EncodeFloat64(%v)) = %v", v, got)
		}
	}
}

// TestEncodeFloat32RoundTrip 验证 float32 编解码往返一致。
func TestEncodeFloat32RoundTrip(t *testing.T) {
	values := []float32{0, 1.5, -3.25, math.MaxFloat32, math.SmallestNonzeroFloat32}
	for _, v := range values {
		b := binary.EncodeFloat32(v)
		if len(b) != 4 {
			t.Fatalf("EncodeFloat32(%v) 长度 = %d，期望 4", v, len(b))
		}
		if got := binary.DecodeFloat32(b); got != v {
			t.Errorf("DecodeFloat32(EncodeFloat32(%v)) = %v", v, got)
		}
	}
}

// TestLittleEndianOrder 断言编码结果为小端序，低位字节在前。
func TestLittleEndianOrder(t *testing.T) {
	cases := []struct {
		name string
		got  []byte
		want []byte
	}{
		{"EncodeInt32(1)", binary.EncodeInt32(1), []byte{1, 0, 0, 0}},
		{"EncodeInt64(1)", binary.EncodeInt64(1), []byte{1, 0, 0, 0, 0, 0, 0, 0}},
		{"EncodeUint64(1)", binary.EncodeUint64(1), []byte{1, 0, 0, 0, 0, 0, 0, 0}},
		{
			"EncodeInt32(0x01020304)",
			binary.EncodeInt32(0x01020304),
			[]byte{0x04, 0x03, 0x02, 0x01},
		},
		{
			"EncodeInt32(-1)",
			binary.EncodeInt32(-1),
			[]byte{0xff, 0xff, 0xff, 0xff},
		},
		{
			"EncodeFloat32(1.5)",
			binary.EncodeFloat32(1.5),
			[]byte{0x00, 0x00, 0xc0, 0x3f},
		},
	}
	for _, c := range cases {
		if !bytes.Equal(c.got, c.want) {
			t.Errorf("%s = %v，期望 %v", c.name, c.got, c.want)
		}
	}
}

// TestDecodeShortAndEmpty 验证字节数不足时高位补 0，空切片与 nil 解码为 0。
func TestDecodeShortAndEmpty(t *testing.T) {
	if got := binary.DecodeInt64([]byte{1}); got != 1 {
		t.Errorf("DecodeInt64([]byte{1}) = %d，期望 1", got)
	}
	if got := binary.DecodeInt64([]byte{0x01, 0x02}); got != 0x0201 {
		t.Errorf("DecodeInt64([]byte{0x01,0x02}) = %d，期望 0x0201", got)
	}
	if got := binary.DecodeUint64([]byte{0xff}); got != 0xff {
		t.Errorf("DecodeUint64([]byte{0xff}) = %d，期望 255", got)
	}
	if got := binary.DecodeInt32([]byte{1, 0}); got != 1 {
		t.Errorf("DecodeInt32([]byte{1,0}) = %d，期望 1", got)
	}
	if got := binary.DecodeFloat32([]byte{0x00, 0x00}); got != 0 {
		t.Errorf("DecodeFloat32([]byte{0,0}) = %v，期望 0", got)
	}

	var nilBytes []byte
	if got := binary.DecodeInt64(nilBytes); got != 0 {
		t.Errorf("DecodeInt64(nil) = %d，期望 0", got)
	}
	if got := binary.DecodeUint64(nil); got != 0 {
		t.Errorf("DecodeUint64(nil) = %d，期望 0", got)
	}
	if got := binary.DecodeInt32(nil); got != 0 {
		t.Errorf("DecodeInt32(nil) = %d，期望 0", got)
	}
	if got := binary.DecodeFloat64(nil); got != 0 {
		t.Errorf("DecodeFloat64(nil) = %v，期望 0", got)
	}
	if got := binary.DecodeFloat32([]byte{}); got != 0 {
		t.Errorf("DecodeFloat32(空切片) = %v，期望 0", got)
	}
}

// TestDecodeLongBytesTruncated 验证字节数超出时只取前面的字节。
func TestDecodeLongBytesTruncated(t *testing.T) {
	if got := binary.DecodeInt32([]byte{1, 0, 0, 0, 9, 9}); got != 1 {
		t.Errorf("DecodeInt32 超长切片 = %d，期望 1", got)
	}
	if got := binary.DecodeInt64([]byte{1, 0, 0, 0, 0, 0, 0, 0, 9}); got != 1 {
		t.Errorf("DecodeInt64 超长切片 = %d，期望 1", got)
	}
	if got := binary.DecodeUint64([]byte{1, 0, 0, 0, 0, 0, 0, 0, 9}); got != 1 {
		t.Errorf("DecodeUint64 超长切片 = %d，期望 1", got)
	}
}

// TestNegativeRoundTrip 单独覆盖 int32/int64 负数往返。
func TestNegativeRoundTrip(t *testing.T) {
	for _, v := range []int32{-1, -2, -255, -123456} {
		if got := binary.DecodeInt32(binary.EncodeInt32(v)); got != v {
			t.Errorf("int32 负数往返：%d -> %d", v, got)
		}
	}
	for _, v := range []int64{-1, -2, -255, -1234567890123} {
		if got := binary.DecodeInt64(binary.EncodeInt64(v)); got != v {
			t.Errorf("int64 负数往返：%d -> %d", v, got)
		}
	}
}
