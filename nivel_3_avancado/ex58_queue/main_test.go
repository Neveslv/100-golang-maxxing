package main

import "testing"

func TestQueue(t *testing.T) {
	fila := NovaQueue()
	fila.Enqueue(1)
	fila.Enqueue(2)
	if got, _ := fila.Dequeue(); got != 1 {
		t.Fatalf("Dequeue() = %d, want 1", got)
	}
	if got, _ := fila.Dequeue(); got != 2 {
		t.Fatalf("Dequeue() = %d, want 2", got)
	}
	if _, err := fila.Dequeue(); err == nil {
		t.Fatal("Dequeue em fila vazia deveria falhar")
	}
}
