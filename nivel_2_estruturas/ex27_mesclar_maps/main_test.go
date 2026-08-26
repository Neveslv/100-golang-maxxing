package main

import (
	"reflect"
	"testing"
)

func TestMesclarMapas(t *testing.T) {
	got := MesclarMapas(map[string]float64{"Ana": 8, "Bia": 7}, map[string]float64{"Bia": 9, "Caio": 6})
	want := map[string]float64{"Ana": 8, "Bia": 9, "Caio": 6}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MesclarMapas() = %v, want %v", got, want)
	}
}
