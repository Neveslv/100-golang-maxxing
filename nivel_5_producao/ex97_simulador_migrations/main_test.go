package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestExecutarMigrations(t *testing.T) {
	var ordem []int
	errEsperado := errors.New("falha")
	err := ExecutarMigrations([]Migration{
		func() error { ordem = append(ordem, 1); return nil },
		func() error { ordem = append(ordem, 2); return errEsperado },
		func() error { ordem = append(ordem, 3); return nil },
	})
	if !errors.Is(err, errEsperado) || !reflect.DeepEqual(ordem, []int{1, 2}) {
		t.Fatalf("err=%v ordem=%v", err, ordem)
	}
}
