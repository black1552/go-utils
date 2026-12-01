package excel

// DropdownCol 描述一个下拉列配置。
//
// Column 为列标识（如 B、C），Options 为下拉选项，StartRow 与 EndRow
// 指定下拉框生效的行范围（从 1 开始）；EndRow 小于 StartRow 时默认
// 生成 1000 行下拉框。
//
// 示例：
//
//	col := excel.DropdownCol{
//		Column:   "B",
//		Options:  []string{"启用", "停用"},
//		StartRow: 2,
//		EndRow:   1000,
//	}
type DropdownCol struct {
	Column   string   // 需要下拉框的列标识（如 B、C）
	Options  []string // 下拉选项列表
	StartRow int      // 下拉框起始行（从 1 开始）
	EndRow   int      // 下拉框结束行
}
