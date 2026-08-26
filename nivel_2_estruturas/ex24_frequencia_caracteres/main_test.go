package main

import (
	"reflect"
	"testing"
)

func TestFrequenciaCaracteres(t *testing.T) {
	got := FrequenciaCaracteres("Abba!")
	want := map[rune]int{'a': 2, 'b': 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FrequenciaCaracteres() = %v, want %v", got, want)
	}
}
