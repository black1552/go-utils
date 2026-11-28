package tag

import (
	"reflect"
	"testing"
)

// Base 用于验证匿名字段不会被展开。
type Base struct {
	ID int `json:"id"`
}

// User 覆盖带标签、逗号参数、空标签名、"-"、无标签、未导出字段与匿名字段等场景。
type User struct {
	Base
	Name   string `json:"name"`
	Age    int    `json:"age,omitempty"`
	Nick   string `json:",omitempty"`
	Secret string `json:"-"`
	Email  string
	remark string
}

func newUser() User {
	return User{
		Base:   Base{ID: 1},
		Name:   "张三",
		Age:    18,
		Nick:   "小张",
		Secret: "秘密",
		Email:  "test@example.com",
		remark: "备注",
	}
}

func TestGet(t *testing.T) {
	user := newUser()
	want := map[string]any{
		"name":  "张三",
		"age":   18,
		"Nick":  "小张",
		"Email": "test@example.com",
	}

	t.Run("结构体", func(t *testing.T) {
		if got := Get(user, "json"); !reflect.DeepEqual(got, want) {
			t.Errorf("Get() = %#v，期望 %#v", got, want)
		}
	})

	t.Run("结构体指针", func(t *testing.T) {
		if got := Get(&user, "json"); !reflect.DeepEqual(got, want) {
			t.Errorf("Get(*User) = %#v，期望 %#v", got, want)
		}
	})

	t.Run("逗号参数取逗号前的名称", func(t *testing.T) {
		got := Get(user, "json")
		if got["age"] != 18 {
			t.Errorf("Get()[\"age\"] = %#v，期望 18", got["age"])
		}
		if _, ok := got["age,omitempty"]; ok {
			t.Error("Get() 不应包含带逗号参数的完整键 \"age,omitempty\"")
		}
	})

	t.Run("无标签时使用字段名", func(t *testing.T) {
		if got := Get(user, "json")["Email"]; got != "test@example.com" {
			t.Errorf("Get()[\"Email\"] = %#v，期望 test@example.com", got)
		}
	})

	t.Run("空标签名回退字段名", func(t *testing.T) {
		if got := Get(user, "json")["Nick"]; got != "小张" {
			t.Errorf("Get()[\"Nick\"] = %#v，期望 小张", got)
		}
	})

	t.Run("跳过标签为 - 的字段", func(t *testing.T) {
		if _, ok := Get(user, "json")["Secret"]; ok {
			t.Error("Get() 不应包含标签为 - 的字段 Secret")
		}
	})

	t.Run("跳过匿名字段且不展开", func(t *testing.T) {
		got := Get(user, "json")
		if _, ok := got["id"]; ok {
			t.Error("Get() 不应包含匿名字段 Base 的标签 id")
		}
		if _, ok := got["Base"]; ok {
			t.Error("Get() 不应包含匿名字段 Base 本身")
		}
	})

	t.Run("跳过未导出字段", func(t *testing.T) {
		if _, ok := Get(user, "json")["remark"]; ok {
			t.Error("Get() 不应包含未导出字段 remark")
		}
	})

	t.Run("没有该标签时全部使用字段名", func(t *testing.T) {
		want := map[string]any{
			"Name":   "张三",
			"Age":    18,
			"Nick":   "小张",
			"Secret": "秘密",
			"Email":  "test@example.com",
		}
		if got := Get(user, "xml"); !reflect.DeepEqual(got, want) {
			t.Errorf("Get(user, \"xml\") = %#v，期望 %#v", got, want)
		}
	})
}

func TestGetNonStruct(t *testing.T) {
	var nilUser *User
	cases := []struct {
		name   string
		object any
	}{
		{"nil", nil},
		{"整数", 42},
		{"字符串", "user"},
		{"切片", []User{{}}},
		{"map", map[string]any{"name": "张三"}},
		{"nil 结构体指针", nilUser},
		{"空结构体", struct{}{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Get(c.object, "json")
			if got == nil {
				t.Fatal("Get() 返回 nil，期望非 nil 的空映射")
			}
			if len(got) != 0 {
				t.Errorf("Get() = %#v，期望空映射", got)
			}
			if fields := Fields(c.object, "json"); fields == nil || len(fields) != 0 {
				t.Errorf("Fields() = %#v，期望非 nil 的空切片", fields)
			}
			if value, ok := GetByName(c.object, "json", "name"); value != nil || ok {
				t.Errorf("GetByName() = %#v, %v，期望 nil, false", value, ok)
			}
		})
	}
}

func TestGetByName(t *testing.T) {
	user := newUser()
	cases := []struct {
		name    string
		object  any
		tagName string
		field   string
		want    any
		ok      bool
	}{
		{"命中标签名", user, "json", "name", "张三", true},
		{"命中逗号前名称", user, "json", "age", 18, true},
		{"无标签时命中字段名", user, "json", "Email", "test@example.com", true},
		{"空标签名回退字段名", user, "json", "Nick", "小张", true},
		{"不匹配完整标签值", user, "json", "age,omitempty", nil, false},
		{"跳过标签为 - 的字段", user, "json", "Secret", nil, false},
		{"跳过匿名字段", user, "json", "id", nil, false},
		{"字段不存在", user, "json", "missing", nil, false},
		{"空名称", user, "json", "", nil, false},
		{"结构体指针", &user, "json", "name", "张三", true},
		{"nil", nil, "json", "name", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := GetByName(c.object, c.tagName, c.field)
			if ok != c.ok || !reflect.DeepEqual(got, c.want) {
				t.Errorf("GetByName(%#v, %q, %q) = %#v, %v，期望 %#v, %v",
					c.object, c.tagName, c.field, got, ok, c.want, c.ok)
			}
		})
	}
}

func TestFields(t *testing.T) {
	user := newUser()
	want := []string{"name", "age,omitempty", ",omitempty"}

	t.Run("结构体", func(t *testing.T) {
		if got := Fields(user, "json"); !reflect.DeepEqual(got, want) {
			t.Errorf("Fields() = %#v，期望 %#v", got, want)
		}
	})

	t.Run("结构体指针", func(t *testing.T) {
		if got := Fields(&user, "json"); !reflect.DeepEqual(got, want) {
			t.Errorf("Fields(*User) = %#v，期望 %#v", got, want)
		}
	})

	t.Run("保留逗号及其后的选项与声明顺序", func(t *testing.T) {
		got := Fields(user, "json")
		if len(got) != 3 {
			t.Fatalf("Fields() = %#v，期望 3 个元素", got)
		}
		if got[0] != "name" || got[1] != "age,omitempty" || got[2] != ",omitempty" {
			t.Errorf("Fields() = %#v，顺序或内容不符合期望", got)
		}
	})

	t.Run("没有该标签时返回空切片", func(t *testing.T) {
		got := Fields(user, "xml")
		if got == nil || len(got) != 0 {
			t.Errorf("Fields(user, \"xml\") = %#v，期望非 nil 的空切片", got)
		}
	})
}
