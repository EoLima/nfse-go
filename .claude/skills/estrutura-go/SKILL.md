---
name: estrutura-go
description: Use ao criar pasta, pacote, executável ou arquivo Go neste repositório, decidir entre cmd, internal e pkg, ou revisar a estrutura do projeto.
---

# Estrutura de projeto Go

Decide onde cada coisa mora neste repositório. Responda em português.

## Fontes, em ordem de confiança

1. O `CLAUDE.md` e as especificações em `docs/`. Se divergirem desta skill, eles vencem: avise a diferença.
2. Guia oficial do Go: https://go.dev/doc/modules/layout
3. Catálogo da comunidade: https://github.com/golang-standards/project-layout

O terceiro não é um padrão oficial do time do Go, e o próprio README diz isso. Ele também avisa que é exagero para quem está aprendendo ou tem um projeto pequeno. Use-o como lista de nomes conhecidos, nunca como lista de pastas a criar.

## Regras

1. **Pasta só nasce com conteúdo.** Nada de pasta vazia, `.gitkeep` ou "para depois".
2. **Código Go começa em `internal/`.** O compilador impede que outro módulo importe o que está ali, então dá para mudar tudo sem quebrar ninguém.
3. **Cada executável fica em `cmd/<nome>/`**, com `package main`. O nome da pasta vira o nome do binário. O `main` lê argumentos e ambiente, chama `internal/` e define o código de saída. Regra de negócio não mora ali.
4. **Pacote tem nome do que oferece**, curto, minúsculo e sem `_`: `dps`, `assinatura`. Evite `utils`, `common`, `helpers`, `models`, `services`.
5. **Divida por assunto, não por camada.** Não crie `controllers/`, `repositories/` ou `dto/`.
6. **Arquivo novo antes de pacote novo.** Crie um pacote quando houver um assunto separado, com API pequena. Arquivos do mesmo pacote compartilham tudo, inclusive o que é minúsculo.
7. **Teste fica ao lado do código** (`cnpj.go`, `cnpj_test.go`), e os exemplos em `testdata/` do pacote, que o Go ignora ao compilar.
8. **Sem ciclo de importação**: não compila. Se A e B precisam um do outro, junte os dois ou passe o dado por parâmetro.
9. **Arquivo usado por `go:embed` fica na pasta do pacote que o embute, ou abaixo dela.** O `embed` não aceita `..`.

## Onde colocar

| O que é | Onde | Quando |
|---|---|---|
| Executável | `cmd/<nome>/` | ao criar o programa |
| Lógica da aplicação | `internal/<assunto>/` | sempre, por padrão |
| Biblioteca para outros projetos | pacote público ou módulo próprio | só com pedido explícito de quem mantém |
| Contrato OpenAPI | `api/` | quando houver API HTTP |
| Modelo de configuração, sem segredo | `configs/` | quando um arquivo na raiz não bastar |
| Docker Compose e implantação | `deployments/` | com mais de um arquivo |
| Scripts de desenvolvimento | `scripts/` | quando um comando se repetir |
| Exemplos de uso | `examples/` | quando o programa funcionar |
| Testes que atravessam pacotes | `test/` | quando não couberem ao lado do código |
| Documentação | `docs/` | quando o README não bastar |
| CI do GitHub | `.github/workflows/` | sempre ali, o GitHub exige |

**Não crie:**

- `src/`: costume de outras linguagens.
- `pkg/`: opcional e discutido na comunidade. O guia oficial não usa. Só com pedido explícito.
- `vendor/`: o Go Modules já resolve.
- `internal/app/` e `internal/pkg/`: um nível a mais sem ganho em projeto pequeno.

## Neste projeto

As pastas das etapas 1 a 4 estão na seção "Pastas" do `CLAUDE.md`. As da etapa 5 em diante (IBS/CBS, API, PDF e MCP) se decidem na especificação de cada etapa.

- Não crie a pasta de uma etapa que ainda não chegou.
- CNPJ, CPF e Id ficam como arquivos de `internal/dps/`. Só viram pacote quando outro pacote precisar deles.
- `schemas/` não está no catálogo, e está certo: nome claro do domínio vale mais que nome genérico.
- A partir da etapa 4, compile com `go build -o bin/ ./cmd/nfse`. `bin/` já está no `.gitignore`.

## Como trabalhar

**Ao criar algo:** leia `go.mod` e `CLAUDE.md`, veja `git ls-files`, escolha o lugar pela tabela e explique a escolha em uma frase.

**Ao revisar a estrutura:**

1. Rode `git status -sb`, `git ls-files` e `go list ./...`.
2. Aponte só o que fere uma regra acima, com o motivo e a correção.
3. Se nada ferir, diga que está certo. Não invente mudança.
4. Antes de mover arquivos, mostre a lista e espere a aprovação. Não mova o que está em uso em outra branch ou PR.
5. Mova com `git mv`, num PR só de mudança de lugar. Depois rode `gofmt -l .`, `go vet ./...` e `go test ./...`.

## Para quem vem do C#

| C# | Go |
|---|---|
| Solution (`.sln`) | normalmente um módulo só (`go.mod`) |
| Projeto (`.csproj`) ou namespace | pacote, que é uma pasta |
| `Program.cs` | `cmd/<nome>/main.go` |
| `internal`: visível no assembly | pasta `internal/`: visível só na árvore da pasta que a contém |
| `public` e `private` | inicial maiúscula exporta; minúscula fica no pacote |
| Projeto `Testes` separado | `_test.go` na mesma pasta |

A diferença que mais confunde: em Go a fronteira é o pacote, não o tipo. Não há `private` por struct, e uma pasta por classe cria pacotes demais.
