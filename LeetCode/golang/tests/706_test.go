package tests

import (
	"golang/tasks"
	"testing"
)

func TestConstructor706(t *testing.T) {
	obj := tasks.Constructor706()

	if len(obj.Values) != 1000 {
		t.Fatalf("expected 1000 buckets, got %d", len(obj.Values))
	}
}

func TestPutAndGet706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 100)
	obj.Put706(2, 200)

	tests := []struct {
		key  int
		want int
	}{
		{1, 100},
		{2, 200},
	}

	for _, tt := range tests {
		if got := obj.Get706(tt.key); got != tt.want {
			t.Errorf("Get706(%d) = %d, want %d", tt.key, got, tt.want)
		}
	}
}

func TestGetMissingKey706(t *testing.T) {
	obj := tasks.Constructor706()

	if got := obj.Get706(10); got != -1 {
		t.Errorf("Get706(10) = %d, want -1", got)
	}
}

func TestPutUpdate706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 100)
	obj.Put706(1, 200)

	if got := obj.Get706(1); got != 200 {
		t.Errorf("Get706(1) = %d, want 200", got)
	}

	if got := len(obj.Values[1]); got != 1 {
		t.Errorf("bucket length = %d, want 1", got)
	}
}

func TestCollision706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 100)
	obj.Put706(1001, 200)
	obj.Put706(2001, 300)

	tests := []struct {
		key  int
		want int
	}{
		{1, 100},
		{1001, 200},
		{2001, 300},
	}

	for _, tt := range tests {
		if got := obj.Get706(tt.key); got != tt.want {
			t.Errorf("Get706(%d) = %d, want %d", tt.key, got, tt.want)
		}
	}
}

func TestRemove706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 100)
	obj.Put706(2, 200)

	obj.Remove706(1)

	if got := obj.Get706(1); got != -1 {
		t.Errorf("Get706(1) = %d, want -1", got)
	}

	if got := obj.Get706(2); got != 200 {
		t.Errorf("Get706(2) = %d, want 200", got)
	}
}

func TestRemoveCollision706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 100)
	obj.Put706(1001, 200)
	obj.Put706(2001, 300)

	obj.Remove706(1001)

	tests := []struct {
		key  int
		want int
	}{
		{1, 100},
		{1001, -1},
		{2001, 300},
	}

	for _, tt := range tests {
		if got := obj.Get706(tt.key); got != tt.want {
			t.Errorf("Get706(%d) = %d, want %d", tt.key, got, tt.want)
		}
	}
}

func TestRemoveMissingKey706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 100)
	obj.Remove706(999)

	if got := obj.Get706(1); got != 100 {
		t.Errorf("Get706(1) = %d, want 100", got)
	}
}

func TestZeroValue706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(0, 0)

	if got := obj.Get706(0); got != 0 {
		t.Errorf("Get706(0) = %d, want 0", got)
	}
}

func TestRemoveFirstAndLastCollision706(t *testing.T) {
	obj := tasks.Constructor706()

	obj.Put706(1, 10)
	obj.Put706(1001, 20)
	obj.Put706(2001, 30)

	obj.Remove706(1)
	obj.Remove706(2001)

	if got := obj.Get706(1001); got != 20 {
		t.Errorf("Get706(1001) = %d, want 20", got)
	}
}
