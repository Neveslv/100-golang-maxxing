# meus-100-desafios

Coleção de 100 desafios práticos de Go, organizada em cinco níveis.

Cada exercício possui:

- `main.go`: enunciado, comentários e esqueleto para a resposta do estudante;
- `resposta.go`: implementação funcional de referência;
- `main_test.go`: testes nativos do pacote `testing`.

## Executar

Na raiz deste projeto:

```bash
go test ./...
```

Os exercícios usam somente a biblioteca padrão do Go. APIs HTTP são testadas localmente com `httptest`, e os exercícios de arquivos usam diretórios temporários.

## Organização

- `nivel_1_basico`: fundamentos básicos;
- `nivel_2_estruturas`: slices, maps e structs;
- `nivel_3_avancado`: ponteiros, interfaces, erros e closures;
- `nivel_4_concorrencia`: goroutines, canais, mutexes e contextos;
- `nivel_5_producao`: arquivos, JSON, HTTP, CSV, segurança e arquitetura.
