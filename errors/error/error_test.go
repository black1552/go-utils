package error_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/black1552/go-utils/errors/code"
	gerr "github.com/black1552/go-utils/errors/error"
)

func TestNewAndFormatted(t *testing.T) {
	err := gerr.New("用户不存在")
	if err.Error() != "用户不存在" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if gerr.Code(err) != code.CodeNil {
		t.Fatalf("Code() = %v, want CodeNil", gerr.Code(err))
	}
	if !gerr.HasStack(err) {
		t.Fatal("New() 应记录调用栈")
	}
	if stack := gerr.Stack(err); stack == "" || !strings.Contains(stack, "error_test.go") {
		t.Fatalf("Stack() = %q, want 包含 error_test.go", stack)
	}

	formatted := gerr.Newf("用户 %d 不存在", 1001)
	if formatted.Error() != "用户 1001 不存在" {
		t.Fatalf("Newf().Error() = %q", formatted.Error())
	}
	value, ok := formatted.(*gerr.Error)
	if !ok {
		t.Fatal("Newf() 应返回 *error.Error")
	}
	if value.Text() != "用户 %d 不存在" {
		t.Fatalf("Text() = %q", value.Text())
	}
	if args := value.Args(); len(args) != 1 || args[0] != 1001 {
		t.Fatalf("Args() = %v", args)
	}
	if value.TextWithArgs() != "用户 1001 不存在" {
		t.Fatalf("TextWithArgs() = %q", value.TextWithArgs())
	}

	if err := gerr.NewSkip(1, "skip"); err.Error() != "skip" || !gerr.HasStack(err) {
		t.Fatalf("NewSkip() = %v", err)
	}
	if err := gerr.NewSkipf(1, "skip %d", 2); err.Error() != "skip 2" {
		t.Fatalf("NewSkipf() = %v", err)
	}
}

func TestWrap(t *testing.T) {
	if err := gerr.Wrap(nil, "x"); err != nil {
		t.Fatal("Wrap(nil) 应返回 nil")
	}
	if err := gerr.Wrapf(nil, "%s", "x"); err != nil {
		t.Fatal("Wrapf(nil) 应返回 nil")
	}

	inner := gerr.NewCode(code.CodeNotFound, "用户不存在")
	outer := gerr.Wrap(inner, "查询失败")
	if outer.Error() != "查询失败: 用户不存在" {
		t.Fatalf("Wrap().Error() = %q", outer.Error())
	}
	if gerr.Code(outer) != code.CodeNotFound {
		t.Fatalf("Wrap() 应继承错误码，实际 = %v", gerr.Code(outer))
	}
	if gerr.Unwrap(outer) != inner {
		t.Fatal("Unwrap() 应返回被包装的错误")
	}

	outerf := gerr.Wrapf(inner, "第 %d 次查询失败", 3)
	if outerf.Error() != "第 3 次查询失败: 用户不存在" {
		t.Fatalf("Wrapf().Error() = %q", outerf.Error())
	}

	skip := gerr.WrapSkip(1, inner, "skip")
	if skip.Error() != "skip: 用户不存在" || gerr.Code(skip) != code.CodeNotFound {
		t.Fatalf("WrapSkip() = %v", skip)
	}
	skipf := gerr.WrapSkipf(1, inner, "skip %d", 2)
	if skipf.Error() != "skip 2: 用户不存在" {
		t.Fatalf("WrapSkipf() = %v", skipf)
	}
}

func TestNewCode(t *testing.T) {
	if err := gerr.NewCode(code.CodeNotFound); err.Error() != "未找到" {
		t.Fatalf("仅指定错误码时 Error() = %q, want 未找到", err.Error())
	}
	err := gerr.NewCode(code.CodeNotFound, "a", "b")
	if err.Error() != "a, b" {
		t.Fatalf("NewCode 多个文本 Error() = %q, want a, b", err.Error())
	}
	if gerr.Code(err) != code.CodeNotFound {
		t.Fatalf("Code() = %v", gerr.Code(err))
	}

	formatted := gerr.NewCodef(code.CodeInvalidParameter, "参数 %s 无效", "name")
	if formatted.Error() != "参数 name 无效" || gerr.Code(formatted) != code.CodeInvalidParameter {
		t.Fatalf("NewCodef() = %v", formatted)
	}

	skip := gerr.NewCodeSkip(code.CodeNotFound, 1, "a", "b")
	if skip.Error() != "a, b" {
		t.Fatalf("NewCodeSkip() = %v", skip)
	}
	skipf := gerr.NewCodeSkipf(code.CodeNotFound, 1, "skip %d", 2)
	if skipf.Error() != "skip 2" {
		t.Fatalf("NewCodeSkipf() = %v", skipf)
	}

	if err := gerr.WrapCode(code.CodeOperationFailed, nil, "x"); err != nil {
		t.Fatal("WrapCode(nil) 应返回 nil")
	}
	if err := gerr.WrapCodef(code.CodeOperationFailed, nil, "%s", "x"); err != nil {
		t.Fatal("WrapCodef(nil) 应返回 nil")
	}
	if err := gerr.WrapCodeSkip(code.CodeOperationFailed, 1, nil, "x"); err != nil {
		t.Fatal("WrapCodeSkip(nil) 应返回 nil")
	}
	if err := gerr.WrapCodeSkipf(code.CodeOperationFailed, 1, nil, "%s", "x"); err != nil {
		t.Fatal("WrapCodeSkipf(nil) 应返回 nil")
	}

	wrapped := gerr.WrapCode(code.CodeOperationFailed, errors.New("root"), "a", "b")
	if wrapped.Error() != "a, b: root" || gerr.Code(wrapped) != code.CodeOperationFailed {
		t.Fatalf("WrapCode() = %v", wrapped)
	}
}

func TestCodeAndHasCode(t *testing.T) {
	if gerr.Code(nil) != code.CodeNil {
		t.Fatal("Code(nil) 应返回 CodeNil")
	}
	if gerr.Code(errors.New("x")) != code.CodeNil {
		t.Fatal("普通错误应返回 CodeNil")
	}

	base := gerr.NewCode(code.CodeNotFound, "root")
	wrapped := gerr.Wrap(base, "outer")
	if !gerr.HasCode(wrapped, code.CodeNotFound) {
		t.Fatal("HasCode() 应沿错误链找到错误码")
	}
	if gerr.HasCode(wrapped, code.CodeInvalidParameter) {
		t.Fatal("HasCode() 不应匹配未出现的错误码")
	}
	if gerr.HasCode(nil, code.CodeNil) {
		t.Fatal("HasCode(nil) 应返回 false")
	}

	value := wrapped.(*gerr.Error)
	value.SetCode(code.CodeInvalidParameter)
	if gerr.Code(wrapped) != code.CodeInvalidParameter {
		t.Fatalf("SetCode() 后 Code() = %v", gerr.Code(wrapped))
	}
}

func TestCauseCurrentUnwrap(t *testing.T) {
	root := gerr.NewCode(code.CodeNotFound, "root")
	wrapped := gerr.Wrap(gerr.Wrap(root, "middle"), "outer")

	if got := gerr.Cause(wrapped).Error(); got != "root" {
		t.Fatalf("Cause() = %q, want root", got)
	}
	if gerr.Cause(nil) != nil {
		t.Fatal("Cause(nil) 应返回 nil")
	}

	stdRoot := errors.New("std root")
	if got := gerr.Cause(gerr.Wrap(stdRoot, "outer")); got != stdRoot {
		t.Fatalf("Cause(std) = %v, want %v", got, stdRoot)
	}

	current := gerr.Current(wrapped)
	if current == nil || current.Error() != "outer" {
		t.Fatalf("Current() = %v, want outer", current)
	}
	if gerr.Current(wrapped.(*gerr.Error).Unwrap()) == nil {
		t.Fatal("Current() 应返回当前层级错误")
	}
	if gerr.Current(nil) != nil {
		t.Fatal("Current(nil) 应返回 nil")
	}
	if gerr.Unwrap(wrapped) == nil {
		t.Fatal("Unwrap() 应返回下一层错误")
	}
	if gerr.Unwrap(nil) != nil {
		t.Fatal("Unwrap(nil) 应返回 nil")
	}
	if gerr.Unwrap(errors.New("x")) != nil {
		t.Fatal("Unwrap(普通错误) 应返回 nil")
	}
}

func TestStackAndFormat(t *testing.T) {
	err := gerr.NewCode(code.CodeNotFound, "用户不存在")
	if got := fmt.Sprintf("%v", err); got != "用户不存在" {
		t.Fatalf("%%v = %q", got)
	}
	if got := fmt.Sprintf("%-v", err); got != "用户不存在" {
		t.Fatalf("%%-v = %q", got)
	}
	if got := fmt.Sprintf("%+s", err); got != gerr.Stack(err) {
		t.Fatalf("%%+s 应等于 Stack()")
	}
	if got := fmt.Sprintf("%+v", err); got != err.Error()+"\n"+gerr.Stack(err) {
		t.Fatalf("%%+v 输出不符合预期")
	}

	emptyText := gerr.NewCode(code.CodeInvalidParameter)
	if got := fmt.Sprintf("%-v", emptyText); got != "参数无效" {
		t.Fatalf("空文本 %%-v = %q, want 参数无效", got)
	}
	if got := gerr.Stack(errors.New("std")); got != "std" {
		t.Fatalf("Stack(普通错误) = %q", got)
	}
	if gerr.Stack(nil) != "" {
		t.Fatal("Stack(nil) 应返回空字符串")
	}
	if gerr.HasStack(errors.New("std")) {
		t.Fatal("普通错误不应实现 IStack")
	}
}

func TestEqual(t *testing.T) {
	if !gerr.Equal(nil, nil) {
		t.Fatal("Equal(nil, nil) 应为 true")
	}
	if gerr.Equal(nil, gerr.New("x")) {
		t.Fatal("Equal(nil, err) 应为 false")
	}
	if !gerr.Equal(gerr.New("x"), gerr.New("x")) {
		t.Fatal("文本相同且无错误码的错误应相等")
	}
	if gerr.Equal(gerr.New("x"), gerr.New("y")) {
		t.Fatal("文本不同的错误不应相等")
	}
	if !gerr.Equal(gerr.NewCode(code.CodeNotFound, "x"), gerr.NewCode(code.CodeNotFound, "x")) {
		t.Fatal("错误码与文本相同的错误应相等")
	}
	if gerr.Equal(gerr.NewCode(code.CodeNotFound, "x"), gerr.NewCode(code.CodeInvalidParameter, "x")) {
		t.Fatal("错误码不同的错误不应相等")
	}
}

func TestIsAsHasError(t *testing.T) {
	base := gerr.NewCode(code.CodeNotFound, "root")
	wrapped := gerr.Wrap(base, "outer")

	if !gerr.Is(wrapped, base) {
		t.Fatal("Is() 应识别错误链中的错误")
	}
	if !gerr.HasError(wrapped, base) {
		t.Fatal("HasError() 应等价于 Is()")
	}
	var target *gerr.Error
	if !gerr.As(wrapped, &target) {
		t.Fatal("As() 应匹配 *error.Error")
	}
	if target != wrapped {
		t.Fatal("As() 应把目标设置为匹配的错误")
	}
}

func TestJSON(t *testing.T) {
	err := gerr.NewCode(code.CodeNotFound, "用户不存在")
	data, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		t.Fatalf("Marshal() 返回错误：%v", marshalErr)
	}
	if string(data) != `"用户不存在"` {
		t.Fatalf("Marshal() = %s, want 用户不存在", data)
	}
}

func TestOption(t *testing.T) {
	err := gerr.NewWithOption(gerr.Option{
		Text:  "用户不存在",
		Stack: true,
		Code:  code.CodeNotFound,
	})
	if err.Error() != "用户不存在" || gerr.Code(err) != code.CodeNotFound || !gerr.HasStack(err) {
		t.Fatalf("NewWithOption() = %v", err)
	}
	wrapped := gerr.NewWithOption(gerr.Option{
		Error: err,
		Text:  "查询失败",
	})
	if wrapped.Error() != "查询失败: 用户不存在" {
		t.Fatalf("NewWithOption(wrap).Error() = %q", wrapped.Error())
	}
	deprecated := gerr.NewOption(gerr.Option{Text: "deprecated"})
	if deprecated.Error() != "deprecated" {
		t.Fatalf("NewOption() = %v", deprecated)
	}
}
