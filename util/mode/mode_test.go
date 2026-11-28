package mode

import (
	"os"
	"strconv"
	"testing"
)

func TestConstants(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		want os.FileMode
	}{
		{"ModeRead", ModeRead, 0400},
		{"ModeWrite", ModeWrite, 0200},
		{"ModeExec", ModeExec, 0100},
		{"ModeReadWrite", ModeReadWrite, 0600},
		{"ModeReadWriteExec", ModeReadWriteExec, 0700},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.mode != c.want {
				t.Errorf("%s = %#o，期望 %#o", c.name, c.mode, c.want)
			}
		})
	}
	if got, want := ModeRead|ModeWrite, ModeReadWrite; got != want {
		t.Errorf("ModeRead|ModeWrite = %#o，期望 %#o", got, want)
	}
	if got, want := ModeRead|ModeWrite|ModeExec, ModeReadWriteExec; got != want {
		t.Errorf("ModeRead|ModeWrite|ModeExec = %#o，期望 %#o", got, want)
	}
}

func TestContains(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		flag os.FileMode
		want bool
	}{
		{"0644 含读", 0644, ModeRead, true},
		{"0644 含写", 0644, ModeWrite, true},
		{"0644 不含执行", 0644, ModeExec, false},
		{"0400 含读", 0400, ModeRead, true},
		{"0400 不含写", 0400, ModeWrite, false},
		{"0600 含读写组合", 0600, ModeRead | ModeWrite, true},
		{"0600 与 ModeReadWrite", 0600, ModeReadWrite, true},
		{"0400 缺写导致组合不成立", 0400, ModeRead | ModeWrite, false},
		{"0700 与读写执行组合", 0700, ModeRead | ModeWrite | ModeExec, true},
		{"0755 与 ModeReadWriteExec", 0755, ModeReadWriteExec, true},
		{"0644 与 ModeReadWrite", 0644, ModeReadWrite, true},
		{"0444 与 ModeReadWrite", 0444, ModeReadWrite, false},
		{"0777 含全部属主位", 0777, ModeReadWriteExec, true},
		{"零 mode 不含任何位", 0, ModeRead, false},
		{"零 flag 恒成立", 0644, 0, true},
		{"零 mode 与零 flag", 0, 0, true},
		{"相同的单一位", ModeRead, ModeRead, true},
		{"不同类型的位不混淆", os.ModeDir, ModeRead, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Contains(c.mode, c.flag); got != c.want {
				t.Errorf("Contains(%#o, %#o) = %v，期望 %v", c.mode, c.flag, got, c.want)
			}
		})
	}
}

func TestIsReadable(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		want bool
	}{
		{"0644 可读", 0644, true},
		{"0400 可读", 0400, true},
		{"0600 可读", 0600, true},
		{"0200 不可读", 0200, false},
		{"0000 不可读", 0000, false},
		{"0444 可读", 0444, true},
		{"0004 仅其他用户可读", 0004, false},
		{"0700 可读", 0700, true},
		{"0755 可读", 0755, true},
		{"目录类型位不影响判断", os.ModeDir | 0644, true},
		{"ModeRead 自身可读", ModeRead, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsReadable(c.mode); got != c.want {
				t.Errorf("IsReadable(%#o) = %v，期望 %v", c.mode, got, c.want)
			}
		})
	}
}

func TestIsWritable(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		want bool
	}{
		{"0644 可写", 0644, true},
		{"0200 可写", 0200, true},
		{"0600 可写", 0600, true},
		{"0400 不可写", 0400, false},
		{"0000 不可写", 0000, false},
		{"0222 可写", 0222, true},
		{"0002 仅其他用户可写", 0002, false},
		{"0700 可写", 0700, true},
		{"0444 不可写", 0444, false},
		{"目录类型位不影响判断", os.ModeDir | 0200, true},
		{"ModeWrite 自身可写", ModeWrite, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsWritable(c.mode); got != c.want {
				t.Errorf("IsWritable(%#o) = %v，期望 %v", c.mode, got, c.want)
			}
		})
	}
}

func TestIsExecutable(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		want bool
	}{
		{"0755 可执行", 0755, true},
		{"0100 可执行", 0100, true},
		{"0700 可执行", 0700, true},
		{"0644 不可执行", 0644, false},
		{"0000 不可执行", 0000, false},
		{"0111 可执行", 0111, true},
		{"0011 仅组与其他用户可执行", 0011, false},
		{"0600 不可执行", 0600, false},
		{"0777 可执行", 0777, true},
		{"目录类型位不影响判断", os.ModeDir | 0755, true},
		{"ModeExec 自身可执行", ModeExec, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsExecutable(c.mode); got != c.want {
				t.Errorf("IsExecutable(%#o) = %v，期望 %v", c.mode, got, c.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		want string
	}{
		{"0644", 0644, "0644"},
		{"0000", 0000, "0000"},
		{"0755", 0755, "0755"},
		{"0777", 0777, "0777"},
		{"0400", 0400, "0400"},
		{"0075 补足四位", 0075, "0075"},
		{"ModeRead", ModeRead, "0400"},
		{"ModeReadWrite", ModeReadWrite, "0600"},
		{"ModeReadWriteExec", ModeReadWriteExec, "0700"},
		{"目录类型位被忽略", os.ModeDir | 0755, "0755"},
		{"setuid 位被忽略", os.ModeSetuid | 0755, "0755"},
		{"符号链接类型位被忽略", os.ModeSymlink | 0644, "0644"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := String(c.mode); got != c.want {
				t.Errorf("String(%#o) = %q，期望 %q", c.mode, got, c.want)
			}
		})
	}
}

func TestStringRoundTrip(t *testing.T) {
	modes := []os.FileMode{0, 0400, 0600, 0644, 0700, 0755, 0777, os.ModeDir | 0644}
	for _, mode := range modes {
		s := String(mode)
		if len(s) != 4 {
			t.Errorf("String(%#o) = %q，长度 %d，期望 4", mode, s, len(s))
		}
		parsed, err := strconv.ParseUint(s, 8, 32)
		if err != nil {
			t.Errorf("String(%#o) = %q，无法按八进制解析：%v", mode, s, err)
			continue
		}
		if want := uint64(mode.Perm()); parsed != want {
			t.Errorf("String(%#o) = %q，解析结果为 %#o，期望 %#o", mode, s, parsed, want)
		}
	}
}
