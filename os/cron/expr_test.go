package cron

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestParseCronNext(t *testing.T) {
	base := time.Date(2026, 11, 30, 10, 2, 30, 0, time.UTC)
	cases := []struct {
		expr string
		want time.Time
	}{
		{"0 */5 * * * *", time.Date(2026, 11, 30, 10, 5, 0, 0, time.UTC)},
		{"*/10 * * * * *", time.Date(2026, 11, 30, 10, 2, 40, 0, time.UTC)},
		{"0 0 12 * * *", time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)},
		{"0 0 0 1 1 *", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"0 0 9 * * MON", time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)},
		{"*/5 * * * *", time.Date(2026, 11, 30, 10, 5, 0, 0, time.UTC)},
		{"0 0 0 1 * 1", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
		{"0 0 0 * * 7", time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)},
	}

	for _, testCase := range cases {
		spec, err := parseCron(testCase.expr)
		if err != nil {
			t.Fatalf("parseCron(%q) 返回错误：%v", testCase.expr, err)
		}
		if got := spec.Next(base); !got.Equal(testCase.want) {
			t.Errorf("parseCron(%q).Next() = %v, want %v", testCase.expr, got, testCase.want)
		}
	}
}

func TestParseCronDescriptors(t *testing.T) {
	base := time.Date(2026, 11, 30, 10, 2, 30, 0, time.UTC)
	cases := map[string]time.Time{
		"@hourly":   time.Date(2026, 11, 30, 11, 0, 0, 0, time.UTC),
		"@daily":    time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		"@midnight": time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		"@weekly":   time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC),
		"@monthly":  time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		"@yearly":   time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		"@annually": time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	for expr, want := range cases {
		spec, err := parseCron(expr)
		if err != nil {
			t.Fatalf("parseCron(%q) 返回错误：%v", expr, err)
		}
		if got := spec.Next(base); !got.Equal(want) {
			t.Errorf("parseCron(%q).Next() = %v, want %v", expr, got, want)
		}
	}
}

func TestParseCronEvery(t *testing.T) {
	spec, err := parseCron("@every 1m30s")
	if err != nil {
		t.Fatalf("parseCron(@every) 返回错误：%v", err)
	}
	if spec.every != 90*time.Second {
		t.Fatalf("@every 间隔 = %v, want 90s", spec.every)
	}
}

func TestParseCronInvalid(t *testing.T) {
	invalid := []string{
		"",
		"@every",
		"@every 0s",
		"@every abc",
		"@unknown",
		"1 2 3",
		"60 * * * * *",
		"* * * * * * *",
		"0 0 0 32 * *",
		"0 0 0 * 13 *",
		"0 0 0 * * 8",
		"*/0 * * * * *",
		"5-1 * * * * *",
		"0 0 0 * * MON-",
		"0 0 0 31 2 *",
	}
	for _, expr := range invalid {
		if _, err := parseCron(expr); err == nil {
			t.Errorf("parseCron(%q) 应返回错误，实际为 nil", expr)
		}
	}
}

func TestAddCronEvery(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var count atomic.Int64
	id, err := scheduler.AddCron("@every 15ms", func() {
		count.Add(1)
	})
	if err != nil {
		t.Fatalf("AddCron() 返回错误：%v", err)
	}
	if id == 0 {
		t.Fatal("AddCron() 返回了 0，want 非 0 的任务 ID")
	}
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误：%v", err)
	}

	waitFor(t, func() bool {
		return count.Load() >= 3
	}, "@every 任务至少触发 3 次")
}

func TestAddCronExpression(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var count atomic.Int64
	if _, err := scheduler.AddCron("*/1 * * * * *", func() {
		count.Add(1)
	}); err != nil {
		t.Fatalf("AddCron() 返回错误：%v", err)
	}
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误：%v", err)
	}

	waitFor(t, func() bool {
		return count.Load() >= 1
	}, "cron 表达式任务应触发")
}

func TestAddCronInvalid(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	if id, err := scheduler.AddCron("bad expression", func() {}); err == nil || id != 0 {
		t.Fatalf("AddCron(非法表达式) = (%d, %v), want (0, error)", id, err)
	}
	if id, err := scheduler.AddCron("@every 1s", nil); err == nil || id != 0 {
		t.Fatalf("AddCron(nil 回调) = (%d, %v), want (0, error)", id, err)
	}
	if got := scheduler.Len(); got != 0 {
		t.Fatalf("非法任务不应注册，Len() = %d, want 0", got)
	}
}
