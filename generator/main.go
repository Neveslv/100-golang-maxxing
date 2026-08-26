package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Exercise struct {
	Path        string
	Title       string
	Description string
	Response    string
	Tests       string
}

func main() {
	phase := "all"
	if len(os.Args) > 1 {
		phase = os.Args[1]
	}
	if phase != "red" && phase != "green" && phase != "all" {
		fmt.Fprintln(os.Stderr, "uso: go run ./generator [red|green|all]")
		os.Exit(2)
	}

	exercises := catalog()
	for _, exercise := range exercises {
		directory := filepath.FromSlash(exercise.Path)
		if err := os.MkdirAll(directory, 0o755); err != nil {
			panic(err)
		}
		writeFile(filepath.Join(directory, "main.go"), mainSource(exercise))
		if phase == "red" || phase == "all" {
			writeFile(filepath.Join(directory, "main_test.go"), exercise.Tests)
		}
		if phase == "green" || phase == "all" {
			writeFile(filepath.Join(directory, "resposta.go"), exercise.Response)
		}
	}
	fmt.Printf("gerados %d exercícios na fase %s\n", len(exercises), phase)
}

func writeFile(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		panic(err)
	}
}

func mainSource(exercise Exercise) string {
	return fmt.Sprintf(`package main

// Exercício: %s
//
// Objetivo: %s
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.
func main() {}
`, exercise.Title, exercise.Description)
}

func code(source string) string {
	return strings.ReplaceAll(source, "§", "`")
}
