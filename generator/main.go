package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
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
			referenceDirectory := filepath.Join("referencias", directory)
			if err := os.MkdirAll(referenceDirectory, 0o755); err != nil {
				panic(err)
			}
			writeFile(filepath.Join(referenceDirectory, "resposta.go"), referenceSource(exercise.Response))
		}
	}
	fmt.Printf("gerados %d exercicios na fase %s\n", len(exercises), phase)
}

func writeFile(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		panic(err)
	}
}

func mainSource(exercise Exercise) string {
	const header = `package main

// Exercicio: %s
//
// Objetivo: %s
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
`

	return fmt.Sprintf(header, exercise.Title, exercise.Description) + studentDeclarations(exercise.Response) + "\nfunc main() {}\n"
}

func studentDeclarations(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "resposta.go", source, 0)
	if err != nil {
		panic(err)
	}

	usedImports := map[string]bool{}
	for _, declaration := range file.Decls {
		ast.Inspect(declaration, func(node ast.Node) bool {
			if function, ok := node.(*ast.FuncDecl); ok {
				ast.Inspect(function.Type, collectImportUse(usedImports))
				return false
			}
			if identifier, ok := node.(*ast.Ident); ok {
				usedImports[identifier.Name] = true
			}
			return true
		})
	}

	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok {
			continue
		}
		function.Body = &ast.BlockStmt{List: []ast.Stmt{
			&ast.ExprStmt{X: &ast.CallExpr{
				Fun: &ast.Ident{Name: "panic"},
				Args: []ast.Expr{&ast.BasicLit{
					Kind:  token.STRING,
					Value: strconv.Quote("TODO: implemente " + function.Name.Name),
				}},
			}},
		}}
	}

	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.IMPORT {
			continue
		}
		for _, specification := range general.Specs {
			importSpec := specification.(*ast.ImportSpec)
			if importSpec.Name != nil {
				continue
			}
			path := strings.Trim(importSpec.Path.Value, "\"")
			if !usedImports[filepath.Base(path)] {
				importSpec.Name = &ast.Ident{Name: "_"}
			}
		}
	}

	var output bytes.Buffer
	if err := format.Node(&output, token.NewFileSet(), file); err != nil {
		panic(err)
	}
	return strings.TrimPrefix(output.String(), "package main\n\n")
}

func collectImportUse(used map[string]bool) func(ast.Node) bool {
	return func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok {
			used[identifier.Name] = true
		}
		return true
	}
}

func referenceSource(source string) string {
	return strings.Replace(source, "package main", "package referencia", 1)
}

func code(source string) string {
	return strings.ReplaceAll(source, "Â§", "`")
}
