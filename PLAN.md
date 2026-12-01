# youtrack-cli — Plano

CLI em Go para a plataforma YouTrack (REST API). Foco: MVP enxuto e utilizável,
depois expandir.

## 1. Decisões de arquitetura

| Tema | Decisão | Motivo |
|---|---|---|
| Linguagem | Go 1.26 (mise) | binário único, cross-compile |
| CLI framework | `spf13/cobra` | padrão de facto, subcomandos/help/completion de graça |
| Config | JSON via stdlib em `~/.config/youtrack-cli/config.json` | zero dependência extra; YAML pode entrar depois |
| HTTP | `net/http` + client próprio | API do YouTrack é simples, não precisa de SDK |
| Auth | Permanent Token (`perm:...`) | único método sensato para CLI; OAuth fica fora do MVP |
| Saída | tabela legível por padrão, `--json` para script | integra com `jq` |

### Layout de diretórios

```
.
├── cmd/youtrack/main.go          # entrypoint, só chama cli.Execute()
├── internal/
│   ├── cli/                      # comandos cobra (root, auth, issue, project)
│   ├── config/                   # load/save do config.json + resolução de env
│   ├── youtrack/                 # client HTTP + tipos + endpoints
│   │   ├── client.go             # baseURL, token, do(), tratamento de erro
│   │   ├── types.go              # Issue, Project, User, CustomField
│   │   ├── issues.go
│   │   └── projects.go
│   └── output/                   # renderizador tabela/json
├── PLAN.md
├── README.md
└── Makefile / justfile
```

## 2. Notas da API do YouTrack (o que importa para o MVP)

- Base URL: `https://<host>/api` (cloud: `https://<org>.youtrack.cloud/api`;
  self-hosted antigo pode ter prefixo `/youtrack`).
- Header: `Authorization: Bearer perm:xxxxx` + `Accept: application/json`.
- **`fields` é obrigatório**: sem o query param `fields`, a API devolve só `id`/`$type`.
  Ex: `fields=idReadable,summary,reporter(login),customFields(name,value(name))`.
- Paginação: `$top` e `$skip`.
- Endpoints do MVP:
  - `GET  /api/users/me?fields=login,fullName,email` → validar token
  - `GET  /api/admin/projects?fields=id,name,shortName` → listar/resolver projeto
  - `GET  /api/issues?query=...&fields=...&$top=N` → busca (mesma sintaxe da UI)
  - `GET  /api/issues/{idReadable}?fields=...` → detalhe
  - `POST /api/issues?fields=idReadable` body `{"project":{"id":"0-1"},"summary":"...","description":"..."}`
    (⚠️ precisa do **id interno** do projeto, não do shortName → resolver antes)
  - `POST /api/issues/{id}/comments?fields=id,text` body `{"text":"..."}`
  - `POST /api/commands` body `{"query":"Fixed","issues":[{"idReadable":"X-1"}]}`
    → aplica qualquer comando YouTrack (state, assignee, tag) sem mapear campo a campo
- Erros: HTTP != 2xx com body `{"error":"...","error_description":"..."}` → traduzir
  para mensagem curta (401 = token inválido/expirado, 404 = issue/projeto inexistente).

## 3. Escopo do MVP

```
youtrack auth login [--url URL] [--token TOKEN]   # interativo se faltar flag; valida com /users/me
youtrack auth status                              # quem sou eu / qual instância
youtrack auth logout
youtrack help [comando]                           # árvore completa de comandos e flags
youtrack project list
youtrack mine [-p PROJ] [-q QUERY] [-n 20] [--all]   # atalho: "assignee: me #Unresolved" (alias: me, issue mine)
youtrack issue list [-p PROJ] [-q QUERY] [-n 20] [--json]
youtrack issue view <ID>                          # campos + descrição + comentários
youtrack kb search <termo>... [-p PROJ] [-n 20]   # busca na Knowledge Base
youtrack kb view <ID>                             # artigo em markdown (frontmatter + conteúdo)
youtrack kb sync [--dir DIR]                      # espelha a KB em arquivos locais
youtrack issue sync [-p PROJ] [-q Q] [--no-images] [--max-size MB]  # espelha minhas issues
youtrack issue attachments <ID> [--dir D] [--name TRECHO] [--json]   # lista e baixa anexos (issue + comentários)
youtrack issue create -p PROJ -s "resumo" [-d "desc"]
youtrack issue comment <ID> -m "texto"
```

Flags globais: `--json`, `--verbose` (loga requests), `--config PATH`.

**Fora do MVP:** update de campos custom, attachments, work items/tempo,
agile boards, OAuth, TUI interativa, completions publicadas.

## 4. Fases de execução

### Fase 0 — esqueleto ✅ concluída
1. `go mod init <module-path>`
2. `go get github.com/spf13/cobra`
3. `cmd/youtrack/main.go` + `internal/cli/root.go` com `--json`/`--verbose`
4. `Makefile` (build/test/lint) e `.gitignore`
5. Commit inicial

### Fase 1 — config + auth ✅ concluída
- `internal/config`: struct `{URL, Token}`; precedência
  **flag > env (`YOUTRACK_URL`, `YOUTRACK_TOKEN`) > arquivo**
- salvar `config.json` com permissão `0600`
- `internal/youtrack.Client`: `New(url, token)`, `do(ctx, method, path, query, body, out)`,
  normalização da baseURL (aceita com/sem `/api`), timeout 30s
- comandos `auth login/status/logout` usando `GET /users/me`
- **Marco: `youtrack auth login && youtrack auth status` funciona ponta a ponta**

### Fase 2 — leitura ✅ concluída
- `projects.List()` + `project list`
- `issues.List(query, top)` + `issue list` (default `-p X` vira `project: X`)
- `issues.Get(id)` + `issue view` (inclui comentários)
- `internal/output`: tabela via `text/tabwriter` e `--json` cru
- **Marco: consigo buscar e ler issues reais**

### Fase 3 — escrita 🚧 em andamento
- ✅ `ProjectByShortName` (shortName → id interno)
- ✅ `ProjectFields` + `BuildFieldValue`: tipo do campo no projeto → `$type` e
  formato do valor na issue (enum/estado/owned/versão/build por `name`, usuário por
  `login`, período por `presentation`, simples como texto; single e multi)
- ✅ `CreateIssue` + `issue create` — padrões WTF / Type Análise / Assignee me,
  `-f Campo=valor`, `--description-file`, `--dry-run`
- ✅ `project fields <CHAVE>` — obrigatório, padrão e valores aceitos de cada campo
- `issues.Comment()` + `issue comment`
- **Marco: crio issue e comento pelo terminal**

### Fase KB — base de conhecimento para uso com IA ✅ concluída
- `internal/youtrack/articles.go`: `Articles` (busca), `Article` (com content),
  `EachArticle` (paginado, para o sync)
- `internal/kb`: `Clean` (tira HTML de apresentação), `Slug`, `Store.Sync`
  incremental por `updated` + `.index.json`, `INDEX.md` com a hierarquia
- `kb search` / `kb view` / `kb sync`
- skill `.claude/skills/youtrack-kb/` (symlink em `~/.claude/skills/`) ensinando o
  agente a usar grep local → INDEX.md → API como fallback
- **Ordem de grandeza medida: ~2.300 artigos, 12 MB em disco, sync completo ~20 s, grep ~6 ms**
- Pendente: sync incremental hoje baixa `content` de tudo (20 s mesmo sem
  mudanças). Otimização: buscar só `id,updated` primeiro e pedir o conteúdo
  apenas dos alterados.

### Fase issues-cache — minhas issues offline ✅ concluída
- `youtrack.Attachment` + `EachIssue` (paginado) + `Client.Download`
- `internal/md`: `Clean`/`Slug` extraídos de `kb` para servir aos dois caches
- `internal/issues`: sync incremental, download de imagens para `assets/<ID>/`,
  reescrita dos caminhos no markdown, anexos não baixados viram link absoluto,
  nome de arquivo sanitizado contra path traversal
- skill `.claude/skills/youtrack-issues/`
- **Medido: 7 issues, 16 imagens, 2,6 MB, ~21 s**
- Pendente: anexos de comentários entram na listagem, mas o corpo do comentário
  só tem os caminhos reescritos se o nome do anexo bater com a referência.

### Fase 4 — acabamento
- testes com `httptest.Server` para o client (list/get/create + erros 401/404)
- README com instalação e exemplos
- `goreleaser` ou `make release` cross-compile (linux/darwin, amd64/arm64)

## 4.1 Observações de uso contra uma instância real

- Descrições de issue vêm em **Markdown com HTML embutido** (`<div style=...>`);
  hoje o `issue view` imprime cru. Renderizar/limpar HTML é candidato a melhoria.
- Estados variam por projeto ("A Fazer"/"To Do", "Finalizado"/"Done") — não
  assumir um conjunto fixo de valores de `State`.
- `GET /api/admin/projects` funciona sem permissão de admin (devolve os
  projetos visíveis ao usuário).

## 5. Riscos / pontos de atenção
- **`fields`**: esquecer causa respostas vazias e confusão — centralizar as
  constantes de fields em um só lugar (`youtrack/fields.go`).
- **Custom fields**: valor é polimórfico (`value` pode ser objeto, array, string,
  número ou null) → helper de formatação tolerante, nunca dar panic.
- **URL da instância**: cloud vs self-hosted com context path; normalizar na entrada.
- **Token em disco**: `0600` + nunca logar o token no `--verbose`.
- **Rate limit / timeout**: retry simples só em 429/5xx (pode ficar para a Fase 4).
