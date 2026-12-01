package excel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestCreateExcel(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	path := CreateExcel(
		"数据",
		[]string{"姓名", "状态"},
		[]string{"A", "B"},
		nil,
		"demo.xlsx",
		[]string{"A"},
		nil,
	)
	if path != "/uploads/excel/demo.xlsx" {
		t.Fatalf("CreateExcel() = %q, want /uploads/excel/demo.xlsx", path)
	}

	fullPath := filepath.Join(dir, "resource", "excel", "demo.xlsx")
	if _, err := os.Stat(fullPath); err != nil {
		t.Fatalf("输出文件不存在：%v", err)
	}

	f, err := excelize.OpenFile(fullPath)
	if err != nil {
		t.Fatalf("打开输出文件失败：%v", err)
	}
	defer f.Close()

	rows, err := f.GetRows("数据")
	if err != nil {
		t.Fatalf("读取工作表失败：%v", err)
	}
	if len(rows) == 0 || len(rows[0]) < 2 {
		t.Fatalf("表头行 = %v, want 至少两列", rows)
	}
	if rows[0][0] != "姓名" || rows[0][1] != "状态" {
		t.Fatalf("表头 = %v, want [姓名 状态]", rows[0])
	}
}

func TestCreateExcelWithDropdowns(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	path := CreateExcel(
		"数据",
		[]string{"姓名", "状态"},
		[]string{"A", "B"},
		[]DropdownCol{{Column: "B", Options: []string{"启用", "停用"}, StartRow: 2}},
		"dropdown.xlsx",
		nil,
		nil,
	)
	f, err := excelize.OpenFile(filepath.Join(dir, "resource", filepath.FromSlash(path[len("/uploads/"):])))
	if err != nil {
		t.Fatalf("打开输出文件失败：%v", err)
	}
	defer f.Close()

	validations, err := f.GetDataValidations("数据")
	if err != nil {
		t.Fatalf("读取数据验证失败：%v", err)
	}
	if len(validations) != 1 {
		t.Fatalf("数据验证数量 = %d, want 1", len(validations))
	}
	if validations[0].Sqref != "B2:B1001" {
		t.Fatalf("数据验证范围 = %q, want B2:B1001（从第 2 行起共 1000 行）", validations[0].Sqref)
	}
}

func TestCreateExcelCustomCreator(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	path := CreateExcel("数据", []string{"姓名"}, []string{"A"}, nil, "custom.xlsx", nil, func(f *excelize.File, cols []string) *excelize.File {
		_ = f.SetCellValue("数据", "C1", "自定义")
		return f
	})
	f, err := excelize.OpenFile(filepath.Join(dir, "resource", filepath.FromSlash(path[len("/uploads/"):])))
	if err != nil {
		t.Fatalf("打开输出文件失败：%v", err)
	}
	defer f.Close()

	value, err := f.GetCellValue("数据", "C1")
	if err != nil {
		t.Fatalf("读取单元格失败：%v", err)
	}
	if value != "自定义" {
		t.Fatalf("C1 = %q, want 自定义", value)
	}
}

func TestTransMap(t *testing.T) {
	maps := map[string]string{"male": "男", "female": "女"}

	if got := TransMap(maps, "male", true); got != "男" {
		t.Fatalf("TransMap(male, true) = %q, want 男", got)
	}
	if got := TransMap(maps, "女", false); got != "female" {
		t.Fatalf("TransMap(女, false) = %q, want female", got)
	}
	if got := TransMap(maps, "未知", false); got != "" {
		t.Fatalf("TransMap(未知, false) = %q, want 空字符串", got)
	}
}

func TestJoinOptions(t *testing.T) {
	if got := JoinOptions([]string{"启用", "停用"}); got != "启用, 停用" {
		t.Fatalf("JoinOptions() = %q, want 启用, 停用", got)
	}
	if got := JoinOptions(nil); got != "" {
		t.Fatalf("JoinOptions(nil) = %q, want 空字符串", got)
	}
}

func TestCenterCol(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()

	style := CenterCol(f)
	if style <= 0 {
		t.Fatalf("CenterCol() = %d, want 大于 0 的样式 ID", style)
	}
}
