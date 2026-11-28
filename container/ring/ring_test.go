package ring

import (
	"reflect"
	"testing"
)

func TestRingCapacityNormalization(t *testing.T) {
	tests := []struct {
		size int
		want int
	}{
		{size: -3, want: 1},
		{size: 0, want: 1},
		{size: 1, want: 1},
		{size: 4, want: 4},
	}

	for _, tt := range tests {
		r := New[int](tt.size)
		if got := r.Cap(); got != tt.want {
			t.Errorf("New[int](%d).Cap() = %d, want %d", tt.size, got, tt.want)
		}
		if got := r.Len(); got != 0 {
			t.Errorf("New[int](%d).Len() = %d, want 0", tt.size, got)
		}
	}
}

func TestRingOverwritesOldest(t *testing.T) {
	r := New[int](3)
	for i := 1; i <= 5; i++ {
		r.Push(i)
	}

	if got := r.Len(); got != 3 {
		t.Fatalf("Len() = %d, want 3", got)
	}
	if got := r.Cap(); got != 3 {
		t.Fatalf("Cap() = %d, want 3", got)
	}
	if !r.IsFull() {
		t.Fatal("IsFull() = false, want true")
	}
	if got, want := r.Slice(), []int{3, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Slice() = %v, want %v", got, want)
	}

	r.Push(6)
	if got, want := r.Slice(), []int{4, 5, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Slice() after overwrite = %v, want %v", got, want)
	}
}

func TestRingPopOrder(t *testing.T) {
	r := New[int](3)
	r.Push(1)
	r.Push(2)

	if got, ok := r.Pop(); !ok || got != 1 {
		t.Fatalf("Pop() = (%d, %v), want (1, true)", got, ok)
	}
	if got, ok := r.Pop(); !ok || got != 2 {
		t.Fatalf("Pop() = (%d, %v), want (2, true)", got, ok)
	}
	if got, ok := r.Pop(); ok || got != 0 {
		t.Fatalf("Pop() on empty ring = (%d, %v), want (0, false)", got, ok)
	}

	r.Push(3)
	r.Push(4)
	r.Push(5)
	r.Push(6)
	if got, ok := r.Pop(); !ok || got != 4 {
		t.Fatalf("Pop() after overwrite = (%d, %v), want (4, true)", got, ok)
	}
}

func TestRingLenCapAndIsFull(t *testing.T) {
	r := New[int](2)
	if got := r.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
	if got := r.Cap(); got != 2 {
		t.Fatalf("Cap() = %d, want 2", got)
	}
	if r.IsFull() {
		t.Fatal("IsFull() = true, want false")
	}

	r.Push(1)
	if got := r.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
	if r.IsFull() {
		t.Fatal("IsFull() = true, want false")
	}

	r.Push(2)
	if got := r.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
	if !r.IsFull() {
		t.Fatal("IsFull() = false, want true")
	}

	if _, ok := r.Pop(); !ok {
		t.Fatal("Pop() returned false, want true")
	}
	if got := r.Len(); got != 1 {
		t.Fatalf("Len() after Pop = %d, want 1", got)
	}
	if r.IsFull() {
		t.Fatal("IsFull() after Pop = true, want false")
	}
}

func TestRingClear(t *testing.T) {
	r := New[int](3)
	for i := 1; i <= 4; i++ {
		r.Push(i)
	}
	r.Clear()

	if got := r.Len(); got != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", got)
	}
	if got := r.Cap(); got != 3 {
		t.Fatalf("Cap() after Clear = %d, want 3", got)
	}
	if r.IsFull() {
		t.Fatal("IsFull() after Clear = true, want false")
	}
	if got := r.Slice(); len(got) != 0 {
		t.Fatalf("Slice() after Clear = %v, want empty", got)
	}
	if got, ok := r.Pop(); ok || got != 0 {
		t.Fatalf("Pop() after Clear = (%d, %v), want (0, false)", got, ok)
	}

	r.Push(5)
	r.Push(6)
	if got, ok := r.Pop(); !ok || got != 5 {
		t.Fatalf("Pop() after reuse = (%d, %v), want (5, true)", got, ok)
	}
	if got, ok := r.Pop(); !ok || got != 6 {
		t.Fatalf("Pop() after reuse = (%d, %v), want (6, true)", got, ok)
	}
}

func TestRingSliceOrder(t *testing.T) {
	r := New[int](4)
	for i := 1; i <= 6; i++ {
		r.Push(i)
	}

	got := r.Slice()
	want := []int{3, 4, 5, 6}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Slice() = %v, want %v", got, want)
	}

	got[0] = 99
	if got := r.Slice(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Slice() after mutating returned slice = %v, want %v", got, want)
	}

	if _, ok := r.Pop(); !ok {
		t.Fatal("Pop() returned false, want true")
	}
	r.Push(7)
	r.Push(8)
	if got, want := r.Slice(), []int{5, 6, 7, 8}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Slice() after wrap and overwrite = %v, want %v", got, want)
	}
}
