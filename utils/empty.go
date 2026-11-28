package utils

import "reflect"

// 本文件提供两个通用判空函数，适用于任意类型：
//   - IsNilValue：判断值是否为 nil，包括接口中存放的“类型化 nil”；
//   - IsEmptyValue：判断值是否为空，包括 nil、零值、空字符串、空容器与零值结构体。
//
// 函数名带 Value 后缀，是为了不与 file.go 中判断文件/目录是否为空的
// IsEmpty(path string) 冲突。

// isNilInterface 由需要自定义 nil 判断的类型实现，例如 variable.Var。
type isNilInterface interface {
	IsNil() bool
}

// isEmptyInterface 由需要自定义空值判断的类型实现，例如 variable.Var。
type isEmptyInterface interface {
	IsEmpty() bool
}

// IsNilValue 判断任意值是否为 nil。
//
// 与直接使用 v == nil 相比，它可以识别接口中存放的“类型化 nil”，
// 即 nil 指针、nil map、nil 切片、nil 通道、nil 函数等。
//
// 示例：
//
//	IsNilValue(nil)          // true
//	IsNilValue((*int)(nil))  // true
//	IsNilValue([]int(nil))   // true
//	IsNilValue([]int{})      // false，非 nil 的空切片
//	IsNilValue(0)            // false
//
// 若值实现了 IsNil() bool 接口，则使用该接口的判断结果。
func IsNilValue(value any) bool {
	if value == nil {
		return true
	}
	// reflect.Value 自身也实现了 IsNil() bool，必须先解包，避免误判。
	if v, ok := value.(reflect.Value); ok {
		if !v.IsValid() {
			return true
		}
		if !v.CanInterface() {
			return isNilKind(v)
		}
		value = v.Interface()
	}
	if isNilKind(reflect.ValueOf(value)) {
		return true
	}
	if v, ok := value.(isNilInterface); ok {
		return v.IsNil()
	}
	return false
}

// isNilKind 判断 reflect.Value 是否为 nil；对不可为 nil 的类型返回 false。
func isNilKind(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map,
		reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return rv.IsNil()
	default:
		return false
	}
}

// IsEmptyValue 判断任意值是否为空。
//
// 判空规则（满足任意一条即为空）：
//   - nil 或类型化 nil（同 IsNilValue）；
//   - 布尔值 false；
//   - 数值 0、复数 0；
//   - 空字符串；
//   - 长度为 0 的切片、map、通道；
//   - 所有元素都是零值的数组；
//   - 所有字段都是空值的结构体，包括零值 time.Time；
//   - 实现了 IsEmpty() bool 接口的类型，使用该接口的判断结果。
//
// 注意：非 nil 指针只判断指针本身，不会深入判断它指向的值。
//
// 示例：
//
//	IsEmptyValue("")               // true
//	IsEmptyValue(0)                // true
//	IsEmptyValue([]int{})          // true
//	IsEmptyValue(map[string]int{}) // true
//	IsEmptyValue(time.Time{})      // true
//	IsEmptyValue(struct{}{})       // true
//	IsEmptyValue([2]int{})         // true
//	IsEmptyValue(&struct{}{})      // false，指针本身非 nil
func IsEmptyValue(value any) bool {
	if IsNilValue(value) {
		return true
	}
	if v, ok := value.(reflect.Value); ok {
		if !v.CanInterface() {
			return isEmptyKind(v)
		}
		value = v.Interface()
	}
	if v, ok := value.(isEmptyInterface); ok {
		return v.IsEmpty()
	}
	return isEmptyKind(reflect.ValueOf(value))
}

// isEmptyKind 按 reflect.Kind 判断值是否为空。
func isEmptyKind(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Complex64, reflect.Complex128:
		return rv.Complex() == 0
	case reflect.String, reflect.Map, reflect.Slice, reflect.Chan:
		return rv.Len() == 0
	case reflect.Array, reflect.Struct:
		return rv.IsZero()
	default:
		return false
	}
}
