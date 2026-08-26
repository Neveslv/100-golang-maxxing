# meus-100-desafios — Design

## Objetivo

Criar uma coleção independente de 100 exercícios de Go, organizada em cinco níveis, com uma resposta funcional, um teste nativo e um arquivo educacional por exercício.

## Arquitetura

Cada exercício vive em uma pasta própria e usa `package main`, para que possa ser estudado e executado isoladamente. `resposta.go` contém a implementação de referência; `main_test.go` valida o comportamento público; `main.go` contém o enunciado, a assinatura sugerida e um esqueleto comentado para o aluno.

O projeto usa somente a biblioteca padrão do Go. Operações externas são testadas com recursos locais: `httptest` para HTTP, arquivos temporários para I/O e callbacks ou servidores simulados para APIs.

## Decisões de API

- Funções retornam erros quando a operação pode falhar de forma observável.
- Coleções devolvidas são novas quando isso evita alterar silenciosamente a entrada.
- Exercícios concorrentes encerram seus canais e usam `sync`, `context` ou `sync/atomic` conforme o tema.
- Os exercícios HTTP expõem handlers testáveis; servidores de exemplo são montados sem abrir portas durante os testes.
- O hash de senha usa SHA-256 por ser uma demonstração da biblioteca padrão; não é apresentado como solução de produção para armazenamento de senhas.

## Critério de aceite

Os cinco diretórios de nível, as 100 pastas de exercício e os três arquivos solicitados por exercício existem. `go test ./...` executado na raiz termina com código 0.

