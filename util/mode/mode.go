// Package mode 提供文件权限位（os.FileMode）的常量、判断与格式化工具。
//
// 包内常量均对应属主（user）权限位，可直接与 os.FileMode 按位组合使用：
//
//	os.FileMode(0644) &^ mode.ModeWrite // 0644 去掉属主写权限后为 0444
package mode

import (
	"fmt"
	"os"
)

// 常用权限位常量，均对应属主（user）的权限位，可与 os.FileMode 按位或组合。
const (
	// ModeRead 属主读权限，权限位 0400。
	ModeRead os.FileMode = 0400
	// ModeWrite 属主写权限，权限位 0200。
	ModeWrite os.FileMode = 0200
	// ModeExec 属主执行权限，权限位 0100。
	ModeExec os.FileMode = 0100
	// ModeReadWrite 属主读写权限，权限位 0600。
	ModeReadWrite os.FileMode = 0600
	// ModeReadWriteExec 属主读写执行权限，权限位 0700。
	ModeReadWriteExec os.FileMode = 0700
)

// Contains 判断 mode 是否完整包含 flag 中的全部权限位。
//
// 只有 flag 的每一位都出现在 mode 中才返回 true，mode 中多余的位不影响结果；
// flag 为 0 时按空集合处理，恒返回 true。
//
// 示例：
//
//	mode.Contains(0644, mode.ModeRead)                 // true
//	mode.Contains(0644, mode.ModeWrite)                // false
//	mode.Contains(0600, mode.ModeRead|mode.ModeWrite) // true
//	mode.Contains(0400, mode.ModeRead|mode.ModeWrite) // false
//	mode.Contains(0644, 0)                              // true
func Contains(mode, flag os.FileMode) bool {
	return mode&flag == flag
}

// IsReadable 判断 mode 是否包含属主读权限（ModeRead）。
//
// 只考察属主权限位，因此 0004（仅其他用户可读）返回 false。
//
// 示例：
//
//	mode.IsReadable(0644) // true
//	mode.IsReadable(0400) // true
//	mode.IsReadable(0200) // false
func IsReadable(mode os.FileMode) bool {
	return Contains(mode, ModeRead)
}

// IsWritable 判断 mode 是否包含属主写权限（ModeWrite）。
//
// 只考察属主权限位，因此 0002（仅其他用户可写）返回 false。
//
// 示例：
//
//	mode.IsWritable(0644) // true
//	mode.IsWritable(0200) // true
//	mode.IsWritable(0400) // false
func IsWritable(mode os.FileMode) bool {
	return Contains(mode, ModeWrite)
}

// IsExecutable 判断 mode 是否包含属主执行权限（ModeExec）。
//
// 只考察属主权限位，因此 0011（仅组与其他用户可执行）返回 false。
//
// 示例：
//
//	mode.IsExecutable(0755) // true
//	mode.IsExecutable(0700) // true
//	mode.IsExecutable(0644) // false
func IsExecutable(mode os.FileMode) bool {
	return Contains(mode, ModeExec)
}

// String 返回 mode 的八进制权限表示，不足 4 位时左侧补零，如 "0644"。
//
// 只输出低 9 位权限位（os.FileMode.Perm），文件类型位与
// setuid、setgid、sticky 等特殊位均被忽略。
//
// 示例：
//
//	mode.String(0644)                    // "0644"
//	mode.String(0)                       // "0000"
//	mode.String(mode.ModeReadWriteExec) // "0700"
//	mode.String(os.ModeDir | 0755)       // "0755"
func String(mode os.FileMode) string {
	return fmt.Sprintf("%04o", mode.Perm())
}
