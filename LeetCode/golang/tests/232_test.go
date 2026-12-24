package tests

import (
	"golang/tasks"
	"testing"
)

func TestMyQueue(t *testing.T) {
	q := tasks.Constructo232()

	// 1. Проверяем пустую очередь
	if !q.Empty() {
		t.Fatal("Queue should be empty")
	}

	// 2. Добавляем элементы
	q.Push(1)
	q.Push(2)
	q.Push(3)

	if q.Empty() {
		t.Fatal("Queue should not be empty")
	}

	// 3. Проверяем Peek
	if got := q.Peek(); got != 1 {
		t.Fatalf("Peek() = %d, want 1", got)
	}

	// 4. Проверяем Pop
	if got := q.Pop(); got != 1 {
		t.Fatalf("Pop() = %d, want 1", got)
	}

	// 5. Проверяем повторный Peek
	if got := q.Peek(); got != 2 {
		t.Fatalf("Peek() = %d, want 2", got)
	}

	// 6. Добавляем элемент после Pop
	q.Push(4)

	// 7. Проверяем FIFO
	expected := []int{2, 3, 4}

	for _, want := range expected {
		if got := q.Pop(); got != want {
			t.Fatalf("Pop() = %d, want %d", got, want)
		}
	}

	// 8. Проверяем, что очередь опустела
	if !q.Empty() {
		t.Fatal("Queue should be empty")
	}

	// 9. Проверяем Pop из пустой очереди
	if got := q.Pop(); got != -1 {
		t.Fatalf("Pop() = %d, want -1", got)
	}

	// 10. Проверяем Peek из пустой очереди
	if got := q.Peek(); got != -1 {
		t.Fatalf("Peek() = %d, want -1", got)
	}
}
