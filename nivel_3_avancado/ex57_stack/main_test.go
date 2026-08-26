package main

import "testing"

func TestStack(t *testing.T) {
	stack := NovaStack()
	stack.Push(1)
	stack.Push(2)
	if got, _ := stack.Pop(); got != 2 {
		t.Fatalf("Pop() = %d, want 2", got)
	}
	if got, _ := stack.Pop(); got != 1 {
		t.Fatalf("Pop() = %d, want 1", got)
	}
	if _, err := stack.Pop(); err == nil {
		t.Fatal("Pop em pilha vazia deveria falhar")
	}
}
