package pool

import (
	"sync"
	"testing"
)

func TestPoolGetCallsNewFn(t *testing.T) {
	calls := 0
	p := New(func() int {
		calls++
		return calls
	})

	if got := p.Get(); got != 1 {
		t.Fatalf("first Get() = %d, want 1", got)
	}
	if calls != 1 {
		t.Fatalf("newFn calls after first Get() = %d, want 1", calls)
	}

	if got := p.Get(); got != 2 {
		t.Fatalf("second Get() = %d, want 2", got)
	}
	if calls != 2 {
		t.Fatalf("newFn calls after second Get() = %d, want 2", calls)
	}
}

func TestPoolGetPutReuse(t *testing.T) {
	calls := 0
	p := New(func() int {
		calls++
		return 100 + calls
	}, 4)

	p.Put(1)
	p.Put(2)
	if got := p.Len(); got != 2 {
		t.Fatalf("Len() after Put = %d, want 2", got)
	}

	if got := p.Get(); got != 2 {
		t.Fatalf("first Get() = %d, want 2 (LIFO)", got)
	}
	if got := p.Get(); got != 1 {
		t.Fatalf("second Get() = %d, want 1 (LIFO)", got)
	}
	if calls != 0 {
		t.Fatalf("newFn calls while reusing objects = %d, want 0", calls)
	}
	if got := p.Len(); got != 0 {
		t.Fatalf("Len() after Get = %d, want 0", got)
	}

	if got := p.Get(); got != 101 {
		t.Fatalf("Get() on empty pool = %d, want 101", got)
	}
	if calls != 1 {
		t.Fatalf("newFn calls after empty Get() = %d, want 1", calls)
	}
}

func TestPoolLenAndClear(t *testing.T) {
	calls := 0
	p := New(func() int {
		calls++
		return calls
	})

	for i := 0; i < 3; i++ {
		p.Put(i)
	}
	if got := p.Len(); got != 3 {
		t.Fatalf("Len() = %d, want 3", got)
	}

	p.Clear()
	if got := p.Len(); got != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", got)
	}

	if got := p.Get(); got != 1 {
		t.Fatalf("Get() after Clear = %d, want 1 (from newFn)", got)
	}
	if calls != 1 {
		t.Fatalf("newFn calls after Get() on cleared pool = %d, want 1", calls)
	}

	p.Put(7)
	if got := p.Get(); got != 7 {
		t.Fatalf("Get() after reuse = %d, want 7", got)
	}
	if got := p.Len(); got != 0 {
		t.Fatalf("Len() after reuse = %d, want 0", got)
	}
}

func TestPoolMaxDiscard(t *testing.T) {
	calls := 0
	p := New(func() int {
		calls++
		return 100 + calls
	}, 2)

	p.Put(1)
	p.Put(2)
	p.Put(3)
	if got := p.Len(); got != 2 {
		t.Fatalf("Len() at max = %d, want 2 (third Put should be dropped)", got)
	}

	if got := p.Get(); got != 2 {
		t.Fatalf("first Get() = %d, want 2", got)
	}
	if got := p.Get(); got != 1 {
		t.Fatalf("second Get() = %d, want 1", got)
	}
	if calls != 0 {
		t.Fatalf("newFn calls while reusing objects = %d, want 0", calls)
	}

	if got := p.Get(); got != 101 {
		t.Fatalf("Get() on empty pool = %d, want 101", got)
	}
}

func TestPoolMaxOne(t *testing.T) {
	p := New(func() int { return -1 }, 1)

	p.Put(1)
	p.Put(2)
	if got := p.Len(); got != 1 {
		t.Fatalf("Len() with max 1 = %d, want 1", got)
	}
	if got := p.Get(); got != 1 {
		t.Fatalf("Get() with max 1 = %d, want 1 (second Put dropped)", got)
	}
}

func TestPoolUnlimited(t *testing.T) {
	tests := []struct {
		name string
		max  []int
	}{
		{name: "omit max"},
		{name: "zero max", max: []int{0}},
		{name: "negative max", max: []int{-1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(func() int { return -1 }, tt.max...)
			for i := 0; i < 5; i++ {
				p.Put(i)
			}
			if got := p.Len(); got != 5 {
				t.Fatalf("Len() = %d, want 5 (unlimited)", got)
			}
		})
	}
}

func TestPoolNilNewFn(t *testing.T) {
	p := New[int](nil)

	if got := p.Get(); got != 0 {
		t.Fatalf("Get() with nil newFn = %d, want 0", got)
	}

	p.Put(5)
	if got := p.Get(); got != 5 {
		t.Fatalf("Get() after Put with nil newFn = %d, want 5", got)
	}
}

func TestPoolConcurrent(t *testing.T) {
	const (
		workers = 8
		iters   = 500
	)

	p := New(func() *int {
		v := 0
		return &v
	}, workers)

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				v := p.Get()
				*v++
				p.Put(v)
			}
		}()
	}
	wg.Wait()

	sum := 0
	for p.Len() > 0 {
		v := p.Get()
		if v == nil {
			t.Fatal("Get() returned nil object")
		}
		sum += *v
	}
	if want := workers * iters; sum != want {
		t.Fatalf("sum of object counters = %d, want %d", sum, want)
	}
}
