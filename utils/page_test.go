package utils

import (
	"reflect"
	"testing"
)

func TestPageNewPage(t *testing.T) {
	tests := []struct {
		name              string
		page, size, total int
		wantPage          int
		wantSize          int
		wantTotal         int
	}{
		{name: "全部非法时归一化", page: 0, size: 0, total: -1, wantPage: 1, wantSize: 10, wantTotal: 0},
		{name: "负数归一化", page: -3, size: -5, total: -10, wantPage: 1, wantSize: 10, wantTotal: 0},
		{name: "合法参数保持不变", page: 2, size: 20, total: 35, wantPage: 2, wantSize: 20, wantTotal: 35},
		{name: "size 非法时使用默认值", page: 3, size: 0, total: 100, wantPage: 3, wantSize: 10, wantTotal: 100},
		{name: "total 为 0 保留", page: 1, size: 1, total: 0, wantPage: 1, wantSize: 1, wantTotal: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := NewPage(test.page, test.size, test.total)
			if page == nil {
				t.Fatal("NewPage 返回了 nil")
			}
			if page.Page != test.wantPage || page.Size != test.wantSize || page.Total != test.wantTotal {
				t.Fatalf("NewPage(%d, %d, %d) = {%d, %d, %d}，期望 {%d, %d, %d}",
					test.page, test.size, test.total,
					page.Page, page.Size, page.Total,
					test.wantPage, test.wantSize, test.wantTotal)
			}
		})
	}
}

func TestPageOffsetLimit(t *testing.T) {
	tests := []struct {
		name       string
		page, size int
		wantOffset int
		wantLimit  int
	}{
		{name: "第一页", page: 1, size: 10, wantOffset: 0, wantLimit: 10},
		{name: "第三页", page: 3, size: 20, wantOffset: 40, wantLimit: 20},
		{name: "每页一条", page: 5, size: 1, wantOffset: 4, wantLimit: 1},
		{name: "页大小不是整数倍", page: 5, size: 3, wantOffset: 12, wantLimit: 3},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := NewPage(test.page, test.size, 100)
			if got := page.Offset(); got != test.wantOffset {
				t.Fatalf("Offset = %d，期望 %d", got, test.wantOffset)
			}
			if got := page.Limit(); got != test.wantLimit {
				t.Fatalf("Limit = %d，期望 %d", got, test.wantLimit)
			}
		})
	}
}

func TestPageTotalPage(t *testing.T) {
	tests := []struct {
		name      string
		total     int
		size      int
		wantTotal int
	}{
		{name: "零条记录", total: 0, size: 10, wantTotal: 0},
		{name: "不足一页", total: 1, size: 10, wantTotal: 1},
		{name: "整页整除", total: 30, size: 10, wantTotal: 3},
		{name: "整页整除且总量较大", total: 100, size: 20, wantTotal: 5},
		{name: "不能整除向上取整", total: 35, size: 10, wantTotal: 4},
		{name: "每页一条", total: 7, size: 1, wantTotal: 7},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := NewPage(1, test.size, test.total)
			if got := page.TotalPage(); got != test.wantTotal {
				t.Fatalf("TotalPage = %d，期望 %d（Total=%d，Size=%d）", got, test.wantTotal, test.total, test.size)
			}
		})
	}
}

func TestPageHasPrevHasNext(t *testing.T) {
	tests := []struct {
		name        string
		page        int
		size        int
		total       int
		wantHasPrev bool
		wantHasNext bool
	}{
		{name: "第一页", page: 1, size: 10, total: 100, wantHasPrev: false, wantHasNext: true},
		{name: "中间页", page: 5, size: 10, total: 100, wantHasPrev: true, wantHasNext: true},
		{name: "最后一页", page: 10, size: 10, total: 100, wantHasPrev: true, wantHasNext: false},
		{name: "只有一页", page: 1, size: 10, total: 5, wantHasPrev: false, wantHasNext: false},
		{name: "零条记录", page: 1, size: 10, total: 0, wantHasPrev: false, wantHasNext: false},
		{name: "页码超出总页数", page: 99, size: 10, total: 35, wantHasPrev: true, wantHasNext: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := NewPage(test.page, test.size, test.total)
			if got := page.HasPrev(); got != test.wantHasPrev {
				t.Fatalf("HasPrev = %v，期望 %v", got, test.wantHasPrev)
			}
			if got := page.HasNext(); got != test.wantHasNext {
				t.Fatalf("HasNext = %v，期望 %v", got, test.wantHasNext)
			}
		})
	}
}

func TestPagePageNumbers(t *testing.T) {
	tests := []struct {
		name  string
		total int
		size  int
		want  []int
	}{
		{name: "多页", total: 35, size: 10, want: []int{1, 2, 3, 4}},
		{name: "恰好整页", total: 30, size: 10, want: []int{1, 2, 3}},
		{name: "只有一页", total: 5, size: 10, want: []int{1}},
		{name: "零条记录返回空", total: 0, size: 10, want: []int{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := NewPage(1, test.size, test.total)
			if got := page.PageNumbers(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("PageNumbers = %v，期望 %v", got, test.want)
			}
		})
	}

	// 总页数较大时同样返回全部页码。
	page := NewPage(1, 1, 1000)
	numbers := page.PageNumbers()
	if len(numbers) != 1000 {
		t.Fatalf("PageNumbers 长度 = %d，期望 1000", len(numbers))
	}
	if numbers[0] != 1 || numbers[len(numbers)-1] != 1000 {
		t.Fatalf("PageNumbers 边界 = [%d, %d]，期望 [1, 1000]", numbers[0], numbers[len(numbers)-1])
	}
}

func TestPageNilReceiver(t *testing.T) {
	var page *Page

	if got := page.Offset(); got != 0 {
		t.Fatalf("nil 接收者 Offset = %d，期望 0", got)
	}
	if got := page.Limit(); got != 0 {
		t.Fatalf("nil 接收者 Limit = %d，期望 0", got)
	}
	if got := page.TotalPage(); got != 0 {
		t.Fatalf("nil 接收者 TotalPage = %d，期望 0", got)
	}
	if page.HasPrev() {
		t.Fatal("nil 接收者 HasPrev 应为 false")
	}
	if page.HasNext() {
		t.Fatal("nil 接收者 HasNext 应为 false")
	}
	if got := page.PageNumbers(); got != nil {
		t.Fatalf("nil 接收者 PageNumbers = %v，期望 nil", got)
	}
}
