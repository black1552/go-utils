package utils

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

type convTestAddr struct {
	City string `json:"city"`
}

type convTestBase struct {
	ID int `json:"id"`
}

type convTestUser struct {
	convTestBase
	Name    string       `gconv:"nickname"`
	Age     int          `json:"age"`
	Tags    []string     `json:"tags"`
	Addr    convTestAddr `json:"addr"`
	Score   *float64     `json:"score"`
	Created time.Time    `json:"created"`
	Ignored string       `json:"-"`
	hidden  string
}

func TestConvString(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, ""},
		{"字符串", "hi", "hi"},
		{"字节切片", []byte("hi"), "hi"},
		{"整数", 42, "42"},
		{"浮点数", 1.50, "1.5"},
		{"float32", float32(1.5), "1.5"},
		{"布尔", true, "true"},
		{"时间", time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("CST", 8*3600)), "2024-01-02 03:04:05 +0800 CST"},
		{"零值时间", time.Time{}, ""},
		{"nil 切片", []int(nil), ""},
		{"切片转 JSON", []int{1, 2}, "[1,2]"},
	}
	for _, c := range cases {
		if got := ConvString(c.in); got != c.want {
			t.Errorf("%s: ConvString(%v) = %q，期望 %q", c.name, c.in, got, c.want)
		}
	}

	type simple struct {
		Name string `json:"name"`
	}
	if got := ConvString(simple{Name: "张三"}); got != `{"name":"张三"}` {
		t.Errorf("ConvString 结构体 JSON = %q", got)
	}
}

func TestConvBool(t *testing.T) {
	cases := []struct {
		in   any
		want bool
	}{
		{nil, false},
		{true, true},
		{"true", true},
		{"TRUE", true},
		{"1", true},
		{"0", false},
		{"no", false},
		{"off", false},
		{"false", false},
		{"", false},
		{"abc", true},
		{0, false},
		{1, true},
		{1.5, true},
		{[]int{}, false},
		{[]int{1}, true},
		{map[string]int{}, false},
		{convTestAddr{}, true},
	}
	for _, c := range cases {
		if got := ConvBool(c.in); got != c.want {
			t.Errorf("ConvBool(%v) = %v，期望 %v", c.in, got, c.want)
		}
	}
}

func TestConvInt64(t *testing.T) {
	cases := []struct {
		in   any
		want int64
	}{
		{nil, 0},
		{42, 42},
		{int8(-3), -3},
		{uint16(7), 7},
		{3.9, 3},
		{true, 1},
		{false, 0},
		{"123", 123},
		{"0x1F", 31},
		{"-0x10", -16},
		{"1.9", 1},
		{"-1.9", -1},
		{"abc", 0},
		{[]byte{0x01, 0x02}, 513},
		{json.Number("42"), 42},
	}
	for _, c := range cases {
		if got := ConvInt64(c.in); got != c.want {
			t.Errorf("ConvInt64(%v) = %d，期望 %d", c.in, got, c.want)
		}
	}
}

func TestConvUint64(t *testing.T) {
	cases := []struct {
		in   any
		want uint64
	}{
		{nil, 0},
		{uint64(9), 9},
		{42, 42},
		{-1, 0},
		{3.9, 3},
		{"255", 255},
		{"0x10", 16},
		{"-1", 0},
	}
	for _, c := range cases {
		if got := ConvUint64(c.in); got != c.want {
			t.Errorf("ConvUint64(%v) = %d，期望 %d", c.in, got, c.want)
		}
	}
}

func TestConvFloatAndByte(t *testing.T) {
	if got := ConvFloat64("1.5"); got != 1.5 {
		t.Errorf("ConvFloat64 = %v，期望 1.5", got)
	}
	if got := ConvFloat64("abc"); got != 0 {
		t.Errorf("ConvFloat64 解析失败应为 0，实际 %v", got)
	}
	if got := ConvFloat64(true); got != 1 {
		t.Errorf("ConvFloat64(true) = %v，期望 1", got)
	}
	if got := ConvFloat32(2.5); got != 2.5 {
		t.Errorf("ConvFloat32 = %v，期望 2.5", got)
	}
	n := 300
	if got := ConvByte(n); got != 44 {
		t.Errorf("ConvByte(300) = %d，期望 44", got)
	}
}

func TestConvBytesAndRunes(t *testing.T) {
	if got := ConvBytes("hi"); !reflect.DeepEqual(got, []byte("hi")) {
		t.Errorf("ConvBytes = %v", got)
	}
	if got := ConvBytes(123); !reflect.DeepEqual(got, []byte("123")) {
		t.Errorf("ConvBytes(123) = %q，期望 %q", got, "123")
	}
	if got := ConvBytes(nil); got != nil {
		t.Errorf("ConvBytes(nil) 应为 nil，实际 %v", got)
	}
	runes := ConvRunes("你好")
	if len(runes) != 2 || runes[0] != '你' {
		t.Errorf("ConvRunes = %v", runes)
	}
}

func TestConvTime(t *testing.T) {
	want := time.Date(2024, 1, 2, 3, 4, 5, 0, time.Local)
	if got := ConvTime("2024-01-02 03:04:05"); !got.Equal(want) {
		t.Errorf("ConvTime 默认布局 = %v，期望 %v", got, want)
	}
	rfcWant := time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("CST", 8*3600))
	if got := ConvTime("2024-01-02T03:04:05+08:00"); !got.Equal(rfcWant) {
		t.Errorf("ConvTime RFC3339 = %v，期望 %v", got, rfcWant)
	}
	dateWant := time.Date(2024, 1, 2, 0, 0, 0, 0, time.Local)
	if got := ConvTime("02/01/2024", "02/01/2006"); !got.Equal(dateWant) {
		t.Errorf("ConvTime 指定布局 = %v，期望 %v", got, dateWant)
	}
	if got := ConvTime(int64(1700000000)); !got.Equal(time.Unix(1700000000, 0)) {
		t.Errorf("ConvTime 秒时间戳 = %v", got)
	}
	if got := ConvTime(int64(1700000000123)); !got.Equal(time.Unix(1700000000, 123000000)) {
		t.Errorf("ConvTime 毫秒时间戳 = %v", got)
	}
	if got := ConvTime(int64(1700000000123456789)); !got.Equal(time.Unix(0, 1700000000123456789)) {
		t.Errorf("ConvTime 纳秒时间戳 = %v", got)
	}
	if got := ConvTime(""); !got.IsZero() {
		t.Errorf("ConvTime 空字符串应为零值，实际 %v", got)
	}
	if got := ConvTime("abc"); !got.IsZero() {
		t.Errorf("ConvTime 非法字符串应为零值，实际 %v", got)
	}
}

func TestConvDuration(t *testing.T) {
	if got := ConvDuration("1h30m"); got != 90*time.Minute {
		t.Errorf("ConvDuration = %v，期望 1h30m", got)
	}
	if got := ConvDuration("1500"); got != 1500 {
		t.Errorf("ConvDuration 数字字符串 = %v，期望 1500ns", got)
	}
	if got := ConvDuration(250); got != 250 {
		t.Errorf("ConvDuration 数字 = %v，期望 250ns", got)
	}
	if got := ConvDuration("abc"); got != 0 {
		t.Errorf("ConvDuration 非法字符串应为 0，实际 %v", got)
	}
}

func TestConvSlices(t *testing.T) {
	if got := ConvStrings("hi"); !reflect.DeepEqual(got, []string{"hi"}) {
		t.Errorf("ConvStrings 单值 = %v", got)
	}
	if got := ConvStrings(""); len(got) != 0 {
		t.Errorf("ConvStrings 空字符串应为空切片，实际 %v", got)
	}
	if got := ConvStrings(`["a","b"]`); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("ConvStrings JSON = %v", got)
	}
	if got := ConvStrings([]any{1, true}); !reflect.DeepEqual(got, []string{"1", "true"}) {
		t.Errorf("ConvStrings 混合切片 = %v", got)
	}
	if got := ConvInts(`[1,"2",3.9]`); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("ConvInts = %v，期望 [1 2 3]", got)
	}
	if got := ConvInts(5); !reflect.DeepEqual(got, []int{5}) {
		t.Errorf("ConvInts 单值 = %v", got)
	}
	if got := ConvFloats([]any{1, "2.5", true}); !reflect.DeepEqual(got, []float64{1, 2.5, 1}) {
		t.Errorf("ConvFloats = %v", got)
	}
	if got := ConvBools(`[1,0,"true","off"]`); !reflect.DeepEqual(got, []bool{true, false, true, false}) {
		t.Errorf("ConvBools = %v", got)
	}
	if got := ConvInts(nil); got != nil {
		t.Errorf("ConvInts(nil) 应为 nil，实际 %v", got)
	}
	if got := ConvSliceAny(nil); got != nil {
		t.Errorf("ConvSliceAny(nil) 应为 nil，实际 %v", got)
	}
	if got := ConvSliceAny(`[1,"a"]`); len(got) != 2 || ConvInt(got[0]) != 1 || got[1] != "a" {
		t.Errorf("ConvSliceAny JSON = %v", got)
	}
}

func TestConvMap(t *testing.T) {
	user := convTestUser{
		convTestBase: convTestBase{ID: 1},
		Name:         "张三",
		Age:          18,
		Tags:         []string{"a", "b"},
		Addr:         convTestAddr{City: "北京"},
	}
	m := ConvMap(user)
	if m == nil {
		t.Fatal("ConvMap 返回 nil")
	}
	if m["id"] != 1 || m["nickname"] != "张三" || m["age"] != 18 {
		t.Errorf("ConvMap 结果不正确: %v", m)
	}
	if _, ok := m["Ignored"]; ok {
		t.Error("json:\"-\" 字段不应出现在 map 中")
	}
	if addr, ok := m["addr"].(convTestAddr); !ok || addr.City != "北京" {
		t.Errorf("ConvMap 应为浅转换，addr 实际为 %T", m["addr"])
	}

	deep := ConvMapDeep(user)
	addrMap, ok := deep["addr"].(map[string]any)
	if !ok || addrMap["city"] != "北京" {
		t.Errorf("ConvMapDeep 嵌套 map 不正确: %T %v", deep["addr"], deep["addr"])
	}
	if tags, ok := deep["tags"].([]any); !ok || len(tags) != 2 {
		t.Errorf("ConvMapDeep 切片应转换为 []any，实际 %T", deep["tags"])
	}

	jsonMap := ConvMap(`{"a":1}`)
	if jsonMap == nil || ConvInt(jsonMap["a"]) != 1 {
		t.Errorf("ConvMap JSON 字符串 = %v", jsonMap)
	}

	rawMap := ConvMap(map[any]any{"k": 1})
	if rawMap["k"] != 1 {
		t.Errorf("ConvMap map[any]any = %v", rawMap)
	}

	if got := ConvMap([]int{1, 2}); got != nil {
		t.Errorf("ConvMap 不支持的类型应返回 nil，实际 %v", got)
	}
	if got := ConvMap(nil); got != nil {
		t.Errorf("ConvMap(nil) 应为 nil，实际 %v", got)
	}
}

func TestConvMapStrStrAndToMap(t *testing.T) {
	m := ConvMapStrStr(convTestAddr{City: "上海"})
	if m["city"] != "上海" {
		t.Errorf("ConvMapStrStr = %v", m)
	}

	var target map[string]any
	if err := ConvMapToMap(convTestAddr{City: "深圳"}, &target); err != nil {
		t.Fatalf("ConvMapToMap 出错: %v", err)
	}
	if target["city"] != "深圳" {
		t.Errorf("ConvMapToMap = %v", target)
	}
	var notMap int
	if err := ConvMapToMap(convTestAddr{}, &notMap); err == nil {
		t.Error("ConvMapToMap 目标不是 map 时应返回错误")
	}
}

func TestConvMaps(t *testing.T) {
	maps := ConvMaps(`[{"id":1},{"id":2}]`)
	if len(maps) != 2 || ConvInt(maps[0]["id"]) != 1 || ConvInt(maps[1]["id"]) != 2 {
		t.Errorf("ConvMaps = %v", maps)
	}
	if got := ConvMaps(nil); got != nil {
		t.Errorf("ConvMaps(nil) 应为 nil，实际 %v", got)
	}
}

func TestConvStruct(t *testing.T) {
	user := &convTestUser{Age: 99}
	params := map[string]any{
		"id":       "7",
		"nickname": "张三",
		"age":      18,
		"tags":     []any{"a", "b"},
		"addr":     map[string]any{"city": "北京"},
		"score":    99.5,
		"created":  "2024-01-02 03:04:05",
		"unknown":  "ignored",
	}
	if err := ConvStruct(params, user); err != nil {
		t.Fatalf("ConvStruct 出错: %v", err)
	}
	if user.ID != 7 {
		t.Errorf("内嵌字段 ID = %d，期望 7", user.ID)
	}
	if user.Name != "张三" || user.Age != 18 {
		t.Errorf("Name/Age = %q/%d", user.Name, user.Age)
	}
	if !reflect.DeepEqual(user.Tags, []string{"a", "b"}) {
		t.Errorf("Tags = %v", user.Tags)
	}
	if user.Addr.City != "北京" {
		t.Errorf("Addr.City = %q", user.Addr.City)
	}
	if user.Score == nil || *user.Score != 99.5 {
		t.Errorf("Score = %v", user.Score)
	}
	if !user.Created.Equal(time.Date(2024, 1, 2, 3, 4, 5, 0, time.Local)) {
		t.Errorf("Created = %v", user.Created)
	}
	if user.Ignored != "" {
		t.Errorf("json:\"-\" 字段不应被赋值，实际 %q", user.Ignored)
	}

	// params 中不存在的字段应保留原值。
	keep := &convTestUser{Age: 30, Name: "原值"}
	if err := ConvStruct(map[string]any{"id": 1}, keep); err != nil {
		t.Fatalf("ConvStruct 出错: %v", err)
	}
	if keep.Age != 30 || keep.Name != "原值" || keep.ID != 1 {
		t.Errorf("增量赋值结果不正确: %+v", keep)
	}

	// 字段名本身也应能匹配。
	byField := &convTestUser{}
	if err := ConvStruct(map[string]any{"Name": "王五"}, byField); err != nil {
		t.Fatalf("ConvStruct 出错: %v", err)
	}
	if byField.Name != "王五" {
		t.Errorf("按字段名匹配失败: %q", byField.Name)
	}

	// JSON 字符串输入。
	fromJSON := &convTestUser{}
	if err := ConvStruct(`{"id":5,"nickname":"李四"}`, fromJSON); err != nil {
		t.Fatalf("ConvStruct JSON 出错: %v", err)
	}
	if fromJSON.ID != 5 || fromJSON.Name != "李四" {
		t.Errorf("JSON 输入结果不正确: %+v", fromJSON)
	}

	if err := ConvStruct(params, convTestUser{}); err == nil {
		t.Error("非指针目标应返回错误")
	}
	if err := ConvStruct(params, nil); err == nil {
		t.Error("nil 目标应返回错误")
	}
}

func TestConvStructs(t *testing.T) {
	var users []convTestUser
	if err := ConvStructs(`[{"id":1,"nickname":"a"},{"id":2}]`, &users); err != nil {
		t.Fatalf("ConvStructs 出错: %v", err)
	}
	if len(users) != 2 || users[0].ID != 1 || users[0].Name != "a" || users[1].ID != 2 {
		t.Errorf("ConvStructs = %+v", users)
	}

	var ptrs []*convTestUser
	if err := ConvStructs([]any{map[string]any{"id": 9}}, &ptrs); err != nil {
		t.Fatalf("ConvStructs 指针元素出错: %v", err)
	}
	if len(ptrs) != 1 || ptrs[0] == nil || ptrs[0].ID != 9 {
		t.Errorf("ConvStructs 指针元素 = %v", ptrs)
	}

	var notSlice int
	if err := ConvStructs([]any{}, &notSlice); err == nil {
		t.Error("目标不是切片时应返回错误")
	}
}

func TestConvScan(t *testing.T) {
	var n int
	if err := ConvScan("42", &n); err != nil || n != 42 {
		t.Errorf("ConvScan 基础类型: %d, %v", n, err)
	}

	var ints []int
	if err := ConvScan([]any{1, "2"}, &ints); err != nil {
		t.Fatalf("ConvScan 切片出错: %v", err)
	}
	if !reflect.DeepEqual(ints, []int{1, 2}) {
		t.Errorf("ConvScan 切片 = %v", ints)
	}

	var m map[string]any
	if err := ConvScan(convTestAddr{City: "x"}, &m); err != nil {
		t.Fatalf("ConvScan map 出错: %v", err)
	}
	if m["city"] != "x" {
		t.Errorf("ConvScan map = %v", m)
	}

	var data []byte
	if err := ConvScan("hi", &data); err != nil || string(data) != "hi" {
		t.Errorf("ConvScan []byte = %q, %v", data, err)
	}

	var user convTestUser
	if err := ConvScan(map[string]any{"id": 3}, &user); err != nil || user.ID != 3 {
		t.Errorf("ConvScan 结构体 = %+v, %v", user, err)
	}

	type myString string
	var ms myString
	if err := ConvScan(123, &ms); err != nil || ms != "123" {
		t.Errorf("ConvScan 自定义字符串类型 = %q, %v", ms, err)
	}

	var keyed map[int]string
	if err := ConvScan(map[string]any{"1": "a"}, &keyed); err != nil {
		t.Fatalf("ConvScan 非字符串键 map 出错: %v", err)
	}
	if keyed[1] != "a" {
		t.Errorf("ConvScan 非字符串键 map = %v", keyed)
	}

	if err := ConvScan(nil, nil); err == nil {
		t.Error("nil 指针应返回错误")
	}
}
