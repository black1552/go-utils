package atomic

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestValueNewAndGet(t *testing.T) {
	if got := NewValue[int]().Get(); got != 0 {
		t.Fatalf("NewValue[int]().Get() = %d, want 0", got)
	}
	if got := NewValue("hello").Get(); got != "hello" {
		t.Fatalf("NewValue(\"hello\").Get() = %q, want %q", got, "hello")
	}
	if got := NewValue(42).Get(); got != 42 {
		t.Fatalf("NewValue(42).Get() = %d, want 42", got)
	}
}

func TestValueString(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "int", value: 42, want: "42"},
		{name: "string", value: "hi", want: "hi"},
		{name: "bool", value: true, want: "true"},
		{name: "slice", value: []int{1, 2}, want: "[1 2]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewValue(tt.value).String(); got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValueSetGetSwap(t *testing.T) {
	v := NewValue("a")

	v.Set("b")
	if got := v.Get(); got != "b" {
		t.Fatalf("Get() after Set = %q, want %q", got, "b")
	}

	if old := v.Swap("c"); old != "b" {
		t.Fatalf("Swap() = %q, want %q", old, "b")
	}
	if got := v.Get(); got != "c" {
		t.Fatalf("Get() after Swap = %q, want %q", got, "c")
	}
	if got := v.String(); got != "c" {
		t.Fatalf("String() after Swap = %q, want %q", got, "c")
	}
}

func TestValueZeroValue(t *testing.T) {
	var v Value[int]

	if got := v.Get(); got != 0 {
		t.Fatalf("zero-value Get() = %d, want 0", got)
	}

	v.Set(5)
	if got := v.Get(); got != 5 {
		t.Fatalf("Get() after Set = %d, want 5", got)
	}

	if old := v.Swap(6); old != 5 {
		t.Fatalf("Swap() = %d, want 5", old)
	}
	if got := v.Get(); got != 6 {
		t.Fatalf("Get() after Swap = %d, want 6", got)
	}
}

func TestValueConcurrentSetGet(t *testing.T) {
	const (
		writers = 8
		readers = 8
		iters   = 500
	)
	limit := writers * iters

	v := NewValue(0)
	var wg sync.WaitGroup

	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				v.Set(base + i)
			}
		}(w * iters)
	}

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				if got := v.Get(); got < 0 || got >= limit {
					t.Errorf("Get() = %d, want in [0, %d)", got, limit)
					return
				}
				_ = v.String()
			}
		}()
	}

	wg.Wait()

	if got := v.Get(); got < 0 || got >= limit {
		t.Fatalf("final Get() = %d, want in [0, %d)", got, limit)
	}
}

func TestValueConcurrentSwap(t *testing.T) {
	const n = 500

	v := NewValue(0)
	var sum atomic.Int64
	var wg sync.WaitGroup

	wg.Add(n)
	for i := 1; i <= n; i++ {
		go func(next int) {
			defer wg.Done()
			sum.Add(int64(v.Swap(next)))
		}(i)
	}
	wg.Wait()

	final := v.Get()
	if final < 1 || final > n {
		t.Fatalf("final Get() = %d, want in [1, %d]", final, n)
	}
	// 所有被换出的旧值加上最终值，恰好是写入过的全部值 1..n 之和。
	if got, want := sum.Load()+int64(final), int64(n*(n+1)/2); got != want {
		t.Fatalf("sum of swapped-out values + final = %d, want %d", got, want)
	}
}

func TestIntSetGetAdd(t *testing.T) {
	i := NewInt()

	if got := i.Get(); got != 0 {
		t.Fatalf("NewInt().Get() = %d, want 0", got)
	}
	if got := i.String(); got != "0" {
		t.Fatalf("NewInt().String() = %q, want %q", got, "0")
	}

	i.Set(10)
	if got := i.Get(); got != 10 {
		t.Fatalf("Get() after Set = %d, want 10", got)
	}

	if got := i.Add(5); got != 15 {
		t.Fatalf("Add(5) = %d, want 15", got)
	}
	if got := i.Get(); got != 15 {
		t.Fatalf("Get() after Add(5) = %d, want 15", got)
	}
	if got := i.Add(-20); got != -5 {
		t.Fatalf("Add(-20) = %d, want -5", got)
	}
	if got := i.String(); got != "-5" {
		t.Fatalf("String() = %q, want %q", got, "-5")
	}

	if got := NewInt(42).Get(); got != 42 {
		t.Fatalf("NewInt(42).Get() = %d, want 42", got)
	}
}

func TestIntZeroValue(t *testing.T) {
	var i Int

	if got := i.Get(); got != 0 {
		t.Fatalf("zero-value Get() = %d, want 0", got)
	}
	if got := i.Add(3); got != 3 {
		t.Fatalf("zero-value Add(3) = %d, want 3", got)
	}
	if got := i.String(); got != "3" {
		t.Fatalf("zero-value String() = %q, want %q", got, "3")
	}
}

func TestIntConcurrentAdd(t *testing.T) {
	const (
		workers = 8
		iters   = 1000
	)

	var i Int
	var wg sync.WaitGroup

	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for n := 0; n < iters; n++ {
				i.Add(1)
			}
		}()
	}
	wg.Wait()

	if got, want := i.Get(), workers*iters; got != want {
		t.Fatalf("Get() after concurrent Add = %d, want %d", got, want)
	}
}

func TestBoolSetGetToggle(t *testing.T) {
	b := NewBool()

	if got := b.Get(); got {
		t.Fatal("NewBool().Get() = true, want false")
	}
	if got := NewBool(true).Get(); !got {
		t.Fatal("NewBool(true).Get() = false, want true")
	}

	b.Set(true)
	if got := b.Get(); !got {
		t.Fatal("Get() after Set(true) = false, want true")
	}

	if got := b.Toggle(); got {
		t.Fatal("Toggle() = true, want false")
	}
	if got := b.Get(); got {
		t.Fatal("Get() after Toggle() = true, want false")
	}

	if got := b.Toggle(); !got {
		t.Fatal("Toggle() = false, want true")
	}
	if got := b.Get(); !got {
		t.Fatal("Get() after second Toggle() = false, want true")
	}

	b.Set(false)
	if got := b.Get(); got {
		t.Fatal("Get() after Set(false) = true, want false")
	}
}

func TestBoolZeroValue(t *testing.T) {
	var b Bool

	if got := b.Get(); got {
		t.Fatal("zero-value Get() = true, want false")
	}
	if got := b.Toggle(); !got {
		t.Fatal("zero-value Toggle() = false, want true")
	}
	if got := b.Get(); !got {
		t.Fatal("Get() after Toggle() = false, want true")
	}
}

func TestBoolConcurrentToggle(t *testing.T) {
	const (
		workers = 8
		iters   = 1000
	)

	var b Bool
	var wg sync.WaitGroup

	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for n := 0; n < iters; n++ {
				b.Toggle()
			}
		}()
	}
	wg.Wait()

	// 总翻转次数为偶数，因此最终值必须回到 false。
	if got := b.Get(); got {
		t.Fatal("Get() after even number of concurrent Toggle() = true, want false")
	}
}
