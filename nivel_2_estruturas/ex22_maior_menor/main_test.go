package main

import "testing"

func TestMenorEMaior(t *testing.T) {
	menor, maior := MenorEMaior([]int{8, -2, 5, 10})
	if menor != -2 || maior != 10 {
		t.Fatalf("MenorEMaior() = %d, %d; want -2, 10", menor, maior)
	}
	menor, maior = MenorEMaior(nil)
	if menor != 0 || maior != 0 {
		t.Fatalf("lista vazia = %d, %d; want 0, 0", menor, maior)
	}
}
