package code

import (
	"fmt"
	"testing"
)

func TestCodeBasics(t *testing.T) {
	if CodeNil.Code() != -1 || CodeNil.Message() != "" || CodeNil.Detail() != nil {
		t.Fatalf("CodeNil = (%d, %q, %v)", CodeNil.Code(), CodeNil.Message(), CodeNil.Detail())
	}
	if CodeOK.Code() != 0 || CodeOK.Message() != "OK" {
		t.Fatalf("CodeOK = (%d, %q)", CodeOK.Code(), CodeOK.Message())
	}
	if CodeBusinessValidationFailed.Code() != 300 {
		t.Fatalf("CodeBusinessValidationFailed.Code() = %d, want 300", CodeBusinessValidationFailed.Code())
	}
}

func TestNewAndWithCode(t *testing.T) {
	custom := New(1001, "库存不足", map[string]any{"sku": "A001"})
	if custom.Code() != 1001 || custom.Message() != "库存不足" {
		t.Fatalf("New() = (%d, %q)", custom.Code(), custom.Message())
	}
	if detail, ok := custom.Detail().(map[string]any); !ok || detail["sku"] != "A001" {
		t.Fatalf("New() Detail() = %v", custom.Detail())
	}
	if got := fmt.Sprint(custom); got != "1001:库存不足 map[sku:A001]" {
		t.Fatalf("String() = %q", got)
	}

	withDetail := WithCode(custom, "扩展信息")
	if withDetail.Code() != 1001 || withDetail.Message() != "库存不足" || withDetail.Detail() != "扩展信息" {
		t.Fatalf("WithCode() = (%d, %q, %v)", withDetail.Code(), withDetail.Message(), withDetail.Detail())
	}
}

func TestLocalCodeString(t *testing.T) {
	cases := map[string]localCode{
		"-1":         CodeNil,
		"0:OK":       CodeOK,
		"50:内部错误":    CodeInternalError,
		"300:业务验证失败": CodeBusinessValidationFailed,
	}
	for want, value := range cases {
		if got := fmt.Sprint(value); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}
