package error

import (
	"bytes"
	"container/list"
	"fmt"
	"os"
	"runtime"
	"strings"
)

const (
	// stackFilterKeyLocal 是当前错误包自身的栈过滤关键字。
	stackFilterKeyLocal = "/errors/error/error"
	// stackFilterKeyModule 是当前模块的栈过滤关键字（brief 模式）。
	stackFilterKeyModule = "github.com/black1552/go-utils/"
)

// stackModeBrief 表示当前是否使用简要栈模式。
//
// 默认使用简要模式；可通过环境变量 gf.gerror.stack.mode=detail 切换为详细模式，
// 或通过 gf.gerror.brief=true 切回简要模式。
var stackModeBrief = true

// goRootForFilter 用于过滤 Go 标准库的调用栈。
var goRootForFilter = runtime.GOROOT()

func init() {
	if goRootForFilter != "" {
		goRootForFilter = strings.ReplaceAll(goRootForFilter, "\\", "/")
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("gf.gerror.stack.mode"))) {
	case "brief":
		stackModeBrief = true
	case "detail":
		stackModeBrief = false
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("gf.gerror.brief"))) {
	case "1", "true":
		stackModeBrief = true
	}
}

// isStackModeBrief 返回当前是否使用简要栈模式。
func isStackModeBrief() bool {
	return stackModeBrief
}

// stackInfo 管理单个错误的调用栈信息。
type stackInfo struct {
	Index   int        // 当前错误在完整错误链中的序号
	Message string     // 错误信息字符串
	Lines   *list.List // 当前错误栈的所有行
}

// stackLine 表示一行调用栈信息。
type stackLine struct {
	Function string // 函数名（含完整包路径）
	FileLine string // 源文件与行号
}

// Stack 返回错误的调用栈字符串。
//
// 示例：
//
//	fmt.Println(gerr.Stack())
func (err *Error) Stack() string {
	if err == nil {
		return ""
	}
	var (
		loop      = err
		index     = 1
		infos     []*stackInfo
		briefMode = isStackModeBrief()
	)
	for loop != nil {
		info := &stackInfo{
			Index:   index,
			Message: fmt.Sprintf("%-v", loop),
		}
		index++
		infos = append(infos, info)
		loopLinesOfStackInfo(loop.stack, info, briefMode)
		if loop.error != nil {
			if e, ok := loop.error.(*Error); ok {
				loop = e
			} else {
				infos = append(infos, &stackInfo{
					Index:   index,
					Message: loop.error.Error(),
				})
				break
			}
		} else {
			break
		}
	}
	filterLinesOfStackInfos(infos)
	return formatStackInfos(infos)
}

// filterLinesOfStackInfos 移除后续调用栈中重复出现的行。
func filterLinesOfStackInfos(infos []*stackInfo) {
	var (
		ok      bool
		set     = make(map[string]struct{})
		info    *stackInfo
		line    *stackLine
		removes []*list.Element
	)
	for i := len(infos) - 1; i >= 0; i-- {
		info = infos[i]
		if info.Lines == nil {
			continue
		}
		for n, e := 0, info.Lines.Front(); n < info.Lines.Len(); n, e = n+1, e.Next() {
			line = e.Value.(*stackLine)
			if _, ok = set[line.FileLine]; ok {
				removes = append(removes, e)
			} else {
				set[line.FileLine] = struct{}{}
			}
		}
		if len(removes) > 0 {
			for _, e := range removes {
				info.Lines.Remove(e)
			}
		}
		removes = removes[:0]
	}
}

// formatStackInfos 格式化调用栈信息。
func formatStackInfos(infos []*stackInfo) string {
	buffer := bytes.NewBuffer(nil)
	for i, info := range infos {
		fmt.Fprintf(buffer, "%d. %s\n", i+1, info.Message)
		if info.Lines != nil && info.Lines.Len() > 0 {
			formatStackLines(buffer, info.Lines)
		}
	}
	return buffer.String()
}

// formatStackLines 格式化调用栈行。
func formatStackLines(buffer *bytes.Buffer, lines *list.List) string {
	var (
		line   *stackLine
		space  = "  "
		length = lines.Len()
	)
	for i, e := 0, lines.Front(); i < length; i, e = i+1, e.Next() {
		line = e.Value.(*stackLine)
		if i >= 9 {
			space = " "
		}
		fmt.Fprintf(
			buffer,
			"   %d).%s%s\n        %s\n",
			i+1, space, line.Function, line.FileLine,
		)
	}
	return buffer.String()
}

// loopLinesOfStackInfo 遍历调用栈并生成栈行信息。
func loopLinesOfStackInfo(st stack, info *stackInfo, briefMode bool) {
	if st == nil {
		return
	}
	for _, p := range st {
		if fn := runtime.FuncForPC(p - 1); fn != nil {
			file, line := fn.FileLine(p - 1)
			if briefMode {
				// 简要模式：过滤本模块自身的调用栈（保留测试文件帧，便于单元测试观察）。
				if strings.Contains(file, stackFilterKeyModule) && !strings.HasSuffix(file, "_test.go") {
					continue
				}
			} else {
				// 详细模式：仅过滤当前错误包自身的调用栈。
				if strings.Contains(file, stackFilterKeyLocal) {
					continue
				}
			}
			if strings.Contains(file, "<") {
				continue
			}
			if goRootForFilter != "" &&
				len(file) >= len(goRootForFilter) &&
				file[0:len(goRootForFilter)] == goRootForFilter {
				continue
			}
			if info.Lines == nil {
				info.Lines = list.New()
			}
			info.Lines.PushBack(&stackLine{
				Function: fn.Name(),
				FileLine: fmt.Sprintf(`%s:%d`, file, line),
			})
		}
	}
}
