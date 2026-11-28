package utils

// 本文件提供基础分页结构 Page，对应 GoFrame util/gpage 的常用能力，
// 全部基于 Go 标准库实现，不依赖第三方库。
//
// Page 只保存分页参数与总记录数，不关心数据本身；页码统一从 1 开始，
// 计算出的 Offset 可直接用于数据库查询或切片截取。
//
// 所有方法都允许 nil 接收者，调用方无需额外判空即可安全使用。

// Page 表示分页参数与总数。
//
// 字段含义：
//   - Page：当前页，从 1 开始；
//   - Size：每页数量；
//   - Total：总记录数。
//
// 示例：
//
//	page := utils.NewPage(2, 10, 35) // 第 2 页，每页 10 条，共 35 条
//	fmt.Println(page.Offset(), page.Limit()) // 10 10
type Page struct {
	Page  int // 当前页，从 1 开始
	Size  int // 每页数量
	Total int // 总记录数
}

// NewPage 创建分页对象，并对参数做归一化处理。
//
// 归一化规则：page 小于 1 时取 1，size 小于 1 时取 10，total 小于 0 时取 0。
//
// 示例：
//
//	page := utils.NewPage(0, 0, -1) // 归一化为 Page=1、Size=10、Total=0
func NewPage(page, size, total int) *Page {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if total < 0 {
		total = 0
	}
	return &Page{
		Page:  page,
		Size:  size,
		Total: total,
	}
}

// Offset 返回当前页第一条记录相对起点的偏移量，即 (Page-1)*Size。
//
// 接收者为 nil 时返回 0。
//
// 示例：
//
//	page := utils.NewPage(3, 20, 0)
//	offset := page.Offset() // 40
func (p *Page) Offset() int {
	if p == nil {
		return 0
	}
	return (p.Page - 1) * p.Size
}

// Limit 返回每页数量，即 Size。
//
// 接收者为 nil 时返回 0。
//
// 示例：
//
//	page := utils.NewPage(1, 20, 0)
//	limit := page.Limit() // 20
func (p *Page) Limit() int {
	if p == nil {
		return 0
	}
	return p.Size
}

// TotalPage 返回总页数，按 Total/Size 向上取整。
//
// Total 为 0 时返回 0；接收者为 nil 或 Size 非正时同样返回 0。
//
// 示例：
//
//	utils.NewPage(1, 10, 35).TotalPage() // 4
//	utils.NewPage(1, 10, 30).TotalPage() // 3
//	utils.NewPage(1, 10, 0).TotalPage()  // 0
func (p *Page) TotalPage() int {
	if p == nil || p.Total <= 0 || p.Size <= 0 {
		return 0
	}
	return (p.Total + p.Size - 1) / p.Size
}

// HasPrev 判断是否存在上一页，即 Page 大于 1。
//
// 接收者为 nil 时返回 false。
//
// 示例：
//
//	utils.NewPage(1, 10, 100).HasPrev() // false
//	utils.NewPage(2, 10, 100).HasPrev() // true
func (p *Page) HasPrev() bool {
	if p == nil {
		return false
	}
	return p.Page > 1
}

// HasNext 判断是否存在下一页，即 Page 小于 TotalPage()。
//
// 接收者为 nil 时返回 false。
//
// 示例：
//
//	utils.NewPage(1, 10, 100).HasNext()  // true
//	utils.NewPage(10, 10, 100).HasNext() // false
func (p *Page) HasNext() bool {
	if p == nil {
		return false
	}
	return p.Page < p.TotalPage()
}

// PageNumbers 返回从 1 到 TotalPage() 的全部页码。
//
// 这里不做省略号折叠，总页数较大时也会返回完整列表；接收者为 nil 时返回 nil。
//
// 示例：
//
//	utils.NewPage(1, 10, 35).PageNumbers() // [1 2 3 4]
//	utils.NewPage(1, 10, 0).PageNumbers()  // []
func (p *Page) PageNumbers() []int {
	if p == nil {
		return nil
	}
	totalPage := p.TotalPage()
	numbers := make([]int, totalPage)
	for i := range numbers {
		numbers[i] = i + 1
	}
	return numbers
}
