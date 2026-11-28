package queue

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestQueueFIFO(t *testing.T) {
	q := New[int](4)
	for i := 1; i <= 5; i++ {
		q.Push(i)
	}

	for i := 1; i <= 5; i++ {
		got, ok := q.Pop()
		if !ok {
			t.Fatalf("Pop() #%d returned false, want true", i)
		}
		if got != i {
			t.Fatalf("Pop() #%d = %d, want %d", i, got, i)
		}
	}

	if _, ok := q.Pop(); ok {
		t.Fatal("Pop() on empty queue returned true, want false")
	}
}

func TestQueueEmptyPopAndPeek(t *testing.T) {
	q := New[string]()

	if got, ok := q.Pop(); ok || got != "" {
		t.Fatalf("Pop() = (%q, %v), want (\"\", false)", got, ok)
	}
	if got, ok := q.Peek(); ok || got != "" {
		t.Fatalf("Peek() = (%q, %v), want (\"\", false)", got, ok)
	}

	q.Push("first")
	if got, ok := q.Peek(); !ok || got != "first" {
		t.Fatalf("Peek() = (%q, %v), want (\"first\", true)", got, ok)
	}
	if got := q.Len(); got != 1 {
		t.Fatalf("Len() after Peek = %d, want 1", got)
	}
}

func TestQueueLenAndIsEmpty(t *testing.T) {
	q := New[int]()

	if got := q.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
	if !q.IsEmpty() {
		t.Fatal("IsEmpty() = false, want true")
	}

	q.Push(10)
	q.Push(20)
	if got := q.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
	if q.IsEmpty() {
		t.Fatal("IsEmpty() = true, want false")
	}

	if _, ok := q.Pop(); !ok {
		t.Fatal("Pop() returned false, want true")
	}
	if got := q.Len(); got != 1 {
		t.Fatalf("Len() after Pop = %d, want 1", got)
	}
}

func TestQueueClearAndReuse(t *testing.T) {
	q := New[int]()
	q.Push(1)
	q.Push(2)
	q.Clear()

	if got := q.Len(); got != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", got)
	}
	if !q.IsEmpty() {
		t.Fatal("IsEmpty() after Clear = false, want true")
	}
	if _, ok := q.Peek(); ok {
		t.Fatal("Peek() after Clear returned true, want false")
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop() after Clear returned true, want false")
	}

	q.Push(3)
	q.Push(4)
	if got, ok := q.Pop(); !ok || got != 3 {
		t.Fatalf("Pop() after reuse = (%d, %v), want (3, true)", got, ok)
	}
	if got, ok := q.Pop(); !ok || got != 4 {
		t.Fatalf("Pop() after reuse = (%d, %v), want (4, true)", got, ok)
	}
}

func TestQueueZeroValue(t *testing.T) {
	var q Queue[int]

	if !q.IsEmpty() {
		t.Fatal("zero-value Queue IsEmpty() = false, want true")
	}
	if got := q.Len(); got != 0 {
		t.Fatalf("zero-value Queue Len() = %d, want 0", got)
	}

	q.Push(1)
	q.Push(2)
	if got, ok := q.Pop(); !ok || got != 1 {
		t.Fatalf("Pop() = (%d, %v), want (1, true)", got, ok)
	}
	if got, ok := q.Pop(); !ok || got != 2 {
		t.Fatalf("Pop() = (%d, %v), want (2, true)", got, ok)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop() on empty zero-value Queue returned true, want false")
	}

	q.Push(3)
	if got, ok := q.Pop(); !ok || got != 3 {
		t.Fatalf("Pop() after reuse = (%d, %v), want (3, true)", got, ok)
	}
}

func TestQueueConcurrent(t *testing.T) {
	const (
		producers   = 8
		perProducer = 1000
	)

	q := New[int]()
	var produceWG sync.WaitGroup
	produceWG.Add(producers)
	for p := 0; p < producers; p++ {
		go func(base int) {
			defer produceWG.Done()
			for i := 0; i < perProducer; i++ {
				q.Push(base + i)
			}
		}(p * perProducer)
	}
	produceWG.Wait()

	want := producers * perProducer
	if got := q.Len(); got != want {
		t.Fatalf("Len() after concurrent Push = %d, want %d", got, want)
	}

	var consumeWG sync.WaitGroup
	var count atomic.Int64
	var sum atomic.Int64
	consumeWG.Add(producers)
	for i := 0; i < producers; i++ {
		go func() {
			defer consumeWG.Done()
			for {
				v, ok := q.Pop()
				if !ok {
					return
				}
				count.Add(1)
				sum.Add(int64(v))
			}
		}()
	}
	consumeWG.Wait()

	if got := count.Load(); got != int64(want) {
		t.Fatalf("concurrent Pop count = %d, want %d", got, want)
	}
	wantSum := int64(want * (want - 1) / 2)
	if got := sum.Load(); got != wantSum {
		t.Fatalf("concurrent Pop sum = %d, want %d", got, wantSum)
	}
	if !q.IsEmpty() {
		t.Fatal("IsEmpty() after concurrent Pop = false, want true")
	}
}
