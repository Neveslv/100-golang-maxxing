# meus-100-desafios Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Gerar 100 exercícios independentes de Go, cada um com resposta, teste nativo e arquivo educacional, todos aprovados por `go test ./...`.

**Architecture:** O módulo raiz contém cinco níveis; cada exercício é um pacote separado. Um gerador local produz o scaffolding, os testes e as respostas a partir de uma tabela explícita de exercícios, preservando APIs pequenas e independentes.

**Tech Stack:** Go, biblioteca padrão, `testing`, `net/http/httptest`, `encoding/json`, `encoding/csv`, `sync`, `context`, `os` e `time`.

**Spec:** `docs/superpowers/specs/2026-08-26-meus-100-desafios-design.md`

## Global Constraints

- O módulo deve se chamar `meus-100-desafios`.
- Os nomes das cinco pastas de nível devem seguir exatamente o roteiro.
- Cada exercício deve conter `main.go`, `resposta.go` e `main_test.go`.
- Os testes devem usar apenas o pacote nativo `testing` e dependências da biblioteca padrão.
- A resposta de cada exercício deve ser funcional e simples o suficiente para estudo.
- O repositório local deve ser inicializado com `git init`; nenhum push será feito automaticamente.

---

### Task 1: Criar o módulo e o catálogo

**Files:**
- Create: `go.mod`, `README.md`
- Create: `generator/main.go`
- Create: `docs/superpowers/specs/2026-08-26-meus-100-desafios-design.md`
- Create: `docs/superpowers/plans/2026-08-26-meus-100-desafios.md`

- [ ] Registrar os 100 nomes, descrições, assinaturas e casos de teste no gerador.
- [ ] Criar as cinco pastas de nível e uma pasta por exercício.
- [ ] Escrever `main.go` com comentários em português e um `main` vazio.

### Task 2: Rodar o ciclo RED

**Files:**
- Create: `nivel_*/ex*/main_test.go`

- [ ] Gerar os testes table-driven antes de gerar as implementações.
- [ ] Executar `go test ./...` e confirmar falha de compilação por funções ainda ausentes.

### Task 3: Implementar níveis 1 a 3

**Files:**
- Create: `nivel_1_basico/ex*/resposta.go`
- Create: `nivel_2_estruturas/ex*/resposta.go`
- Create: `nivel_3_avancado/ex*/resposta.go`

- [ ] Implementar os exercícios 01–60 usando somente a biblioteca padrão.
- [ ] Formatar com `gofmt`.
- [ ] Executar os testes dos três níveis e corrigir qualquer falha real.

### Task 4: Implementar níveis 4 e 5

**Files:**
- Create: `nivel_4_concorrencia/ex*/resposta.go`
- Create: `nivel_5_producao/ex*/resposta.go`

- [ ] Implementar os exercícios 61–100 com encerramento determinístico de goroutines e handlers testáveis.
- [ ] Formatar com `gofmt`.
- [ ] Executar `go test ./...`.

### Task 5: Validar requisitos e preparar Git

**Files:**
- Modify: nenhum arquivo de código além das correções encontradas na validação.

- [ ] Conferir contagem das pastas e presença dos três arquivos em cada exercício.
- [ ] Executar `go test ./...` novamente como verificação final.
- [ ] Executar `git init` dentro de `meus-100-desafios`.
- [ ] Configurar `origin` para `https://github.com/Neveslv/100-golang-maxxing`.
- [ ] Reportar os comandos necessários para commit e push, sem executá-los automaticamente.

