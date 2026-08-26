package main

import (
	"reflect"
	"testing"
)

func TestProduzirEConsumir(t *testing.T) {
	got := ProduzirEConsumir([]int{1, 2, 3})
	if want := []int{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ProduzirEConsumir() = %v, want %v", got, want)
	}
}
