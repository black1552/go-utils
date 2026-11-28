package meta

import (
	"reflect"
	"testing"
)

func TestGet(t *testing.T) {
	cases := []struct {
		name string
		tag  string
		key  string
		want string
	}{
		{"单个标签", `json:"name"`, "json", "name"},
		{"带逗号参数", `json:"name,omitempty"`, "json", "name,omitempty"},
		{"多个标签共存", `json:"name,omitempty" gorm:"column:name"`, "gorm", "column:name"},
		{"多个标签共存取前面的键", `json:"name,omitempty" gorm:"column:name"`, "json", "name,omitempty"},
		{"缺失键", `json:"name"`, "xml", ""},
		{"空标签", "", "json", ""},
		{"空值", `json:""`, "json", ""},
		{"值中含逗号", `gorm:"column:id;primaryKey,increment"`, "gorm", "column:id;primaryKey,increment"},
		{"值中含空格", `json:"user name"`, "json", "user name"},
		{"值中含转义引号", `json:"a\"b"`, "json", `a"b`},
		{"值为减号", `json:"-"`, "json", "-"},
		{"值中出现其他键名", `json:"xml"`, "xml", ""},
		{"键名是其他键的前缀", `jsonx:"name"`, "json", ""},
		{"键名精确匹配无冒号", `json:"name"`, "jso", ""},
		{"双空格分隔", `json:"a"  xml:"b"`, "xml", "b"},
		{"前后有多余空格", `  json:"name"  `, "json", "name"},
		{"含多个标签与参数", `json:"name,omitempty" xml:"name,attr" gorm:"column:user_name;type:varchar(64)"`, "gorm", "column:user_name;type:varchar(64)"},
		{"缺少冒号", `json`, "json", ""},
		{"引号未闭合", `json:"name`, "json", ""},
		{"冒号后无引号", `json:name`, "json", ""},
		{"空键名", `json:"name"`, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Get(c.tag, c.key); got != c.want {
				t.Errorf("Get(%q, %q) = %q，期望 %q", c.tag, c.key, got, c.want)
			}
		})
	}
}

func TestGetName(t *testing.T) {
	cases := []struct {
		name string
		tag  string
		key  string
		want string
	}{
		{"带逗号参数", `json:"name,omitempty"`, "json", "name"},
		{"无参数", `json:"name"`, "json", "name"},
		{"单参数无名称", `json:",omitempty"`, "json", ""},
		{"仅减号", `json:"-"`, "json", "-"},
		{"缺失键", `json:"name"`, "xml", ""},
		{"空标签", "", "json", ""},
		{"多个逗号参数", `json:"name,omitempty,string"`, "json", "name"},
		{"分号不是分隔符", `gorm:"column:id;primaryKey"`, "gorm", "column:id;primaryKey"},
		{"gorm 复合参数", `gorm:"column:id,primaryKey,autoIncrement"`, "gorm", "column:id"},
		{"多个标签共存", `json:"name,omitempty" gorm:"column:user_name"`, "gorm", "column:user_name"},
		{"非法标签", `json:"name`, "json", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := GetName(c.tag, c.key); got != c.want {
				t.Errorf("GetName(%q, %q) = %q，期望 %q", c.tag, c.key, got, c.want)
			}
		})
	}
}

func TestHas(t *testing.T) {
	cases := []struct {
		name string
		tag  string
		key  string
		want bool
	}{
		{"存在的键", `json:"name"`, "json", true},
		{"多个标签共存", `json:"name" gorm:"column:id"`, "gorm", true},
		{"不存在的键", `json:"name"`, "xml", false},
		{"空标签", "", "json", false},
		{"空值也算存在", `json:""`, "json", true},
		{"值为减号", `json:"-"`, "json", true},
		{"值中出现其他键名", `json:"xml"`, "xml", false},
		{"键名是其他键的前缀", `jsonx:"name"`, "json", false},
		{"非法标签", `json`, "json", false},
		{"引号未闭合", `json:"name`, "json", false},
		{"空键名", `json:"name"`, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Has(c.tag, c.key); got != c.want {
				t.Errorf("Has(%q, %q) = %v，期望 %v", c.tag, c.key, got, c.want)
			}
		})
	}
}

func TestPriority(t *testing.T) {
	tag := `json:"name,omitempty" gorm:"column:user_name"`
	cases := []struct {
		name string
		tag  string
		keys []string
		want string
	}{
		{"取第一个存在的键", tag, []string{"json", "gorm"}, "name"},
		{"跳过不存在的键", tag, []string{"yaml", "xml", "gorm"}, "column:user_name"},
		{"顺序决定结果", tag, []string{"gorm", "json"}, "column:user_name"},
		{"全部不存在", tag, []string{"yaml", "toml"}, ""},
		{"没有候选键", tag, nil, ""},
		{"空标签", "", []string{"json", "gorm"}, ""},
		{"首个存在的键值无名称", `json:",omitempty" gorm:"column:id"`, []string{"json", "gorm"}, ""},
		{"单键命中", `json:"name"`, []string{"json"}, "name"},
		{"单键未命中", `json:"name"`, []string{"xml"}, ""},
		{"重复键", tag, []string{"gorm", "gorm"}, "column:user_name"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Priority(c.tag, c.keys...); got != c.want {
				t.Errorf("Priority(%q, %q) = %q，期望 %q", c.tag, c.keys, got, c.want)
			}
		})
	}
}

func TestWithReflectStructTag(t *testing.T) {
	type user struct {
		ID   int    `json:"id" gorm:"column:id;primaryKey"`
		Name string `json:"name,omitempty" gorm:"column:name" xml:"name"`
		Age  int    `json:"-"`
	}
	typ := reflect.TypeOf(user{})

	idTag := string(typ.Field(0).Tag)
	if got, want := Get(idTag, "gorm"), "column:id;primaryKey"; got != want {
		t.Errorf("Get(%q, %q) = %q，期望 %q", idTag, "gorm", got, want)
	}
	if got, want := GetName(idTag, "gorm"), "column:id;primaryKey"; got != want {
		t.Errorf("GetName(%q, %q) = %q，期望 %q", idTag, "gorm", got, want)
	}

	nameTag := string(typ.Field(1).Tag)
	if got, want := Priority(nameTag, "yaml", "xml", "json"), "name"; got != want {
		t.Errorf("Priority(%q, ...) = %q，期望 %q", nameTag, got, want)
	}
	if got, want := GetName(nameTag, "xml"), "name"; got != want {
		t.Errorf("GetName(%q, %q) = %q，期望 %q", nameTag, "xml", got, want)
	}

	ageTag := string(typ.Field(2).Tag)
	if !Has(ageTag, "json") {
		t.Errorf("Has(%q, %q) = false，期望 true", ageTag, "json")
	}
	if got, want := Priority(ageTag, "gorm", "json"), "-"; got != want {
		t.Errorf("Priority(%q, ...) = %q，期望 %q", ageTag, got, want)
	}
}
