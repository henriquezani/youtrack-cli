# CLAUDE.md

Orientações para o Claude Code trabalhar neste repositório.

## Projeto

`youtrack-cli` — CLI em Go para a plataforma YouTrack (REST API).
Module path: `github.com/henriquezani/youtrack-cli`.
O plano de execução e o escopo do MVP estão em `PLAN.md` — consulte antes de
começar qualquer fase e mantenha o arquivo atualizado quando o escopo mudar.

## Metodologia: TDD (obrigatório)

Todo código de produção neste repositório nasce de um teste que falha.
O ciclo é **RED → GREEN → REFACTOR**, um comportamento por vez:

1. **RED** — escreva o menor teste possível para o próximo comportamento.
   Rode `go test ./...` e **confirme que ele falha pelo motivo esperado**
   (não por erro de compilação de um typo, não por pacote inexistente que
   você esqueceu de criar). Um teste que nunca foi visto falhando não prova nada.
2. **GREEN** — escreva o mínimo de código de produção para o teste passar.
   Nada de campos, flags, opções ou abstrações "que vamos precisar depois".
3. **REFACTOR** — com a suíte verde, limpe duplicação e nomes.
   Rode os testes de novo antes de seguir.

### Regras não negociáveis

- **Nunca escreva código de produção antes do teste.** Se você já escreveu,
  apague, escreva o teste, veja falhar, e traga o código de volta.
- **Nunca ajuste o teste para acomodar a implementação.** Se o teste está certo
  e o código falha, o código está errado.
- **Nunca marque como pronto com a suíte vermelha ou com testes pulados.**
  Se um teste não passa, diga isso explicitamente com a saída do `go test`.
- **Não faça mock do que você não possui.** Para o YouTrack, teste contra um
  `httptest.NewServer` que devolve payloads reais capturados da API — não crie
  uma interface `YouTrackAPI` só para mockar o `net/http`.
- Bug reportado → **primeiro** um teste que o reproduz (falhando), depois a correção.

### Ordem de trabalho numa tarefa nova

1. Enunciar o comportamento em uma frase ("`auth status` sem config sai com erro
   e código 1").
2. Teste → falha → implementação → verde → refatorar.
3. Repetir para o próximo comportamento até a fase do `PLAN.md` fechar.

## O que testar (e o que não)

**Testar:**
- `internal/youtrack` — montagem de URL/query (`fields`, `$top`), parse das
  respostas, mapeamento de erro HTTP (401/404/429/5xx), custom fields
  polimórficos (objeto/array/string/número/null).
- `internal/config` — precedência **flag > env > arquivo**, permissão `0600`,
  arquivo ausente/corrompido.
- `internal/cli` — comandos executados com `cmd.SetArgs(...)` + buffers de
  saída, checando stdout/stderr e exit code.
- `internal/output` — formatação de tabela e `--json`.

**Não testar:** `main.go` (só delega), getters triviais, a stdlib.

### Convenções de teste

- Table-driven com subtests (`t.Run`) e nomes descritivos do comportamento:
  `TestIssueList_SemProjeto_UsaQueryPadrao`.
- `t.TempDir()` para config; **nunca** escrever em `$HOME` real no teste.
- `t.Setenv` para variáveis de ambiente (auto-restaura).
- Sempre `t.Helper()` em helpers de asserção.
- Testes de client HTTP usam `httptest.NewServer` e verificam **o request**
  (path, query, headers) além da resposta.
- Fixtures JSON grandes vão em `testdata/`.

## Comando `help` — mantenha sempre completo

`youtrack help` lista **toda** a árvore de comandos com seus argumentos e flags
de uma vez (`internal/cli/help.go`), em vez do help por nível do cobra. É a
referência que o usuário e agentes consultam primeiro.

A saída é **gerada a partir da árvore de comandos**, então não existe lista
manual para editar. Em troca, ao adicionar ou alterar um comando você é
responsável por:

1. **`Short` preenchido** em todo comando e subcomando — é a linha que aparece
   no help. Sem `Short`, o comando entra mudo.
2. **`Use` com os argumentos** quando houver: `view <ID>`, `search <termo>...`.
   O help extrai a parte de argumentos daí.
3. **Descrição em toda flag** no `StringVarP`/`IntVarP`/`BoolVar`, incluindo o
   valor padrão quando não for óbvio.
4. **Registrar o comando na árvore** (`root.AddCommand` ou no pai) — sem isso ele
   não existe para o help nem para o usuário.
5. **Rodar `youtrack help`** e conferir como a entrada nova aparece.

Dois testes-guarda em `internal/cli/help_test.go` percorrem a árvore e falham se
algum comando ou flag não aparecer na saída:
`TestHelp_ListaTodosOsComandosDaArvore` e `TestHelp_ListaTodasAsFlags`.
**Não relaxe esses testes** para acomodar um comando novo — corrija o comando.

Quando o comando for útil para o agente, atualize também:
- `.claude/skills/youtrack-kb/SKILL.md` (a skill que o Claude carrega);
- a lista de escopo em `PLAN.md`.

## Comandos

```bash
go test ./...              # suíte completa — rode antes de qualquer commit
go test ./... -run TestX -v
go test ./... -race        # antes de fechar uma fase
go build ./cmd/youtrack
go vet ./...
gofmt -l .                 # deve sair vazio
```

## Estilo de código

- Go idiomático: erros com `fmt.Errorf("...: %w", err)`, `context.Context` como
  primeiro parâmetro em qualquer chamada de rede.
- Sem dependências novas sem necessidade real. Hoje: `cobra` e a stdlib.
- Pacotes em `internal/` — nada de API pública até haver motivo.
- Erros voltados ao usuário são curtos e acionáveis
  ("token inválido ou expirado — rode `youtrack auth login`"), sem stack trace.

## Segurança

- Token de acesso tem permissão `0600` no disco e **nunca** aparece em log,
  em `--verbose`, em mensagem de erro ou em teste.
- Nada de credenciais reais em `testdata/` ou em fixtures.

## Git

- Commits pequenos, um comportamento por commit, sempre com a suíte verde.
- Não commitar nem dar push sem o usuário pedir.

## Code style

- Functions: 4-20 lines. Split if longer.
- Files: under 500 lines. Split by responsibility.
- One thing per function, one responsibility per module (SRP).
- Names: specific and unique. Avoid `data`, `handler`, `Manager`.
  Prefer names that return <5 grep hits in the codebase.
- Types: explicit. No `any`, no `Dict`, no untyped functions.
- No code duplication. Extract shared logic into a function/module.
- Early returns over nested ifs. Max 2 levels of indentation.
- Exception messages must include the offending value and expected shape.

## Comments

- Keep your own comments. Don't strip them on refactor — they carry
  intent and provenance.
- Write WHY, not WHAT. Skip `// increment counter` above `i++`.
- Docstrings on public functions: intent + one usage example.
- Reference issue numbers / commit SHAs when a line exists because
  of a specific bug or upstream constraint.

## Tests

- Tests run with a single command: `<project-specific>`.
- Every new function gets a test. Bug fixes get a regression test.
- Mock external I/O (API, DB, filesystem) with named fake classes,
  not inline stubs.
- Tests must be F.I.R.S.T: fast, independent, repeatable,
  self-validating, timely.

## Dependencies

- Inject dependencies through constructor/parameter, not global/import.
- Wrap third-party libs behind a thin interface owned by this project.

## Structure

- Follow the framework's convention (Rails, Django, Next.js, etc.).
- Prefer small focused modules over god files.
- Predictable paths: controller/model/view, src/lib/test, etc.

## Formatting

- Use the language default formatter (`cargo fmt`, `gofmt`, `prettier`,
  `black`, `rubocop -A`). Don't discuss style beyond that.

## Logging

- Structured JSON when logging for debugging / observability.
- Plain text only for user-facing CLI output.
