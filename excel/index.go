// Package excel 基于 excelize 提供 Excel 模板创建、表头写入、下拉列与样式设置工具。
//
// 主要能力：
//   - 创建带指定工作表名称的 Excel 文件并写入表头；
//   - 为指定列添加下拉选项与提示注释；
//   - 为指定列设置居中样式；
//   - 支持自定义列创建回调，便于扩展列宽、合并单元格等。
//
// 示例：
//
//	path := excel.CreateExcel(
//		"数据",
//		[]string{"姓名", "状态"},
//		[]string{"A", "B"},
//		[]excel.DropdownCol{{Column: "B", Options: []string{"启用", "停用"}, StartRow: 2}},
//		"demo.xlsx",
//		[]string{"A"},
//		nil,
//	)
//	fmt.Println(path) // /uploads/excel/demo.xlsx
package excel

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/black1552/go-utils/log"
	"github.com/black1552/go-utils/os/file"
	"github.com/black1552/go-utils/text/str"
	"github.com/xuri/excelize/v2"
)

// defaultSheetName 是 excelize 新建文件时的默认工作表名称。
const defaultSheetName = "Sheet1"

// CreateExcel 创建 Excel 模板文件并返回可访问的相对路径。
//
// sheetName 为工作表名称；headers 与 cols 一一对应，cols 为列标识（如 A、B）；
// drops 为下拉列配置；centerCol 为需要居中的列；creatCol 为自定义列创建回调，
// 传入 nil 时跳过。函数会把文件保存到当前目录下的 resource/excel/<fileName>，
// 并返回 /uploads/excel/<fileName>。
//
// 创建或保存失败时会 panic（与原始实现保持一致）。
//
// 示例：
//
//	path := excel.CreateExcel("数据", []string{"姓名"}, []string{"A"}, nil, "demo.xlsx", []string{"A"}, nil)
func CreateExcel(sheetName string, headers, cols []string, drops []DropdownCol, fileName string, centerCol []string, creatCol func(f *excelize.File, cols []string) *excelize.File) string {
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			log.Errorf("关闭 Excel 文件失败：%v", err)
		}
	}()

	sheet := sheetName
	if sheet == "" {
		sheet = defaultSheetName
	}
	if sheet != defaultSheetName {
		index, err := f.NewSheet(sheet)
		if err != nil {
			panic(fmt.Sprintf("创建工作表错误：%v", err))
		}
		f.SetActiveSheet(index)
		// 删除默认工作表，避免生成空白页。
		_ = f.DeleteSheet(defaultSheetName)
	}

	// 表头行高度设为 150，便于展示自动换行的表头。
	_ = f.SetRowHeight(sheet, 1, 150)
	for i, header := range headers {
		if i >= len(cols) {
			log.Warnf("表头数量 %d 超过列标识数量 %d，多余表头已忽略", len(headers), len(cols))
			break
		}
		_ = f.SetCellValue(sheet, cols[i]+"1", header)
	}

	if creatCol != nil {
		f = creatCol(f, cols)
	}
	if len(drops) > 0 {
		ExcelDownCol(f, drops, sheet)
	}
	if len(centerCol) > 0 {
		for _, col := range centerCol {
			_ = f.SetColStyle(sheet, col, CenterCol(f))
		}
	}

	basePath := filepath.ToSlash(filepath.Join("excel", fileName))
	pwd, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("获取当前工作目录失败：%v", err))
	}
	fPath := filepath.Join(pwd, "resource", filepath.FromSlash(basePath))
	if err := file.Mkdir(filepath.Dir(fPath)); err != nil {
		panic(fmt.Sprintf("创建 Excel 输出目录失败：%v", err))
	}
	if err := f.SaveAs(fPath); err != nil {
		panic(fmt.Sprintf("导出 Excel 模板文件错误：%v", err))
	}
	return "/uploads/" + basePath
}

// ExcelDownCol 为下拉列添加数据验证与提示注释，并返回传入的文件。
//
// sheetName 可选，默认使用 Sheet1；不传时保持与旧实现一致。
// 添加失败的项目会记录错误并继续处理其它列。
//
// 示例：
//
//	f := excelize.NewFile()
//	f = excel.ExcelDownCol(f, []excel.DropdownCol{
//		{Column: "B", Options: []string{"启用", "停用"}, StartRow: 2},
//	})
func ExcelDownCol(f *excelize.File, dropdownCols []DropdownCol, sheetName ...string) *excelize.File {
	sheet := defaultSheetName
	if len(sheetName) > 0 && sheetName[0] != "" {
		sheet = sheetName[0]
	}

	for _, dropdown := range dropdownCols {
		if dropdown.EndRow < dropdown.StartRow {
			// 默认设置 1000 行下拉框
			dropdown.EndRow = dropdown.StartRow + 999
		}

		// 构建范围字符串（如 "B2:B1000"）
		dvRange := fmt.Sprintf("%s%d:%s%d", dropdown.Column, dropdown.StartRow, dropdown.Column, dropdown.EndRow)

		dv := excelize.NewDataValidation(true) // 允许空值
		dv.SetSqref(dvRange)

		if err := dv.SetDropList(dropdown.Options); err != nil {
			log.Errorf("设置下拉选项失败：%v", err)
			continue
		}
		if err := f.AddDataValidation(sheet, dv); err != nil {
			log.Errorf("添加下拉框失败：%v", err)
			continue
		}

		commentCell := fmt.Sprintf("%s1", dropdown.Column)
		if err := f.AddComment(sheet, excelize.Comment{
			Cell:   commentCell,
			Author: "系统提示",
			Paragraph: []excelize.RichTextRun{
				{Text: "请从下拉列表中选择：\n"},
				{Text: JoinOptions(dropdown.Options)},
			},
		}); err != nil {
			log.Errorf("添加注释失败：%v", err)
			continue
		}
	}
	return f
}

// JoinOptions 把选项列表转换为逗号分隔的字符串，用于注释提示。
//
// 示例：
//
//	text := excel.JoinOptions([]string{"启用", "停用"}) // "启用, 停用"
func JoinOptions(options []string) string {
	return str.Join(options, ", ")
}

// TransMap 在键值映射中按 isCn 决定查询方向并返回对应值。
//
// isCn 为 true 时按 key 查询 value；为 false 时按 value 反查 key。
// 未找到时返回空字符串。
//
// 示例：
//
//	m := map[string]string{"male": "男", "female": "女"}
//	text := excel.TransMap(m, "male", true)  // "男"
//	key := excel.TransMap(m, "男", false)    // "male"
func TransMap(maps map[string]string, key string, isCn bool) string {
	if isCn {
		return maps[key]
	}
	for original, translated := range maps {
		if translated == key {
			return original
		}
	}
	return ""
}

// CenterCol 创建水平、垂直居中的单元格样式，返回样式 ID。
//
// 创建失败时记录错误并返回 0。
//
// 示例：
//
//	f := excelize.NewFile()
//	_ = f.SetColStyle("Sheet1", "A", excel.CenterCol(f))
func CenterCol(f *excelize.File) int {
	style, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		log.Errorf("创建样式失败：%v", err)
		return 0
	}
	return style
}
