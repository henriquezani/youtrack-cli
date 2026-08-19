# youtrack-cli

CLI em Go para a plataforma [YouTrack](https://www.jetbrains.com/youtrack/):
consulta issues e a base de conhecimento (Knowledge Base) direto do terminal,
com saída pensada tanto para humanos quanto para scripts e agentes de IA.

> **Estado atual: somente leitura.** Nenhum comando altera dados no YouTrack.
> Criação de issues, comentários e artigos está planejada (veja `PLAN.md`).

## Instalação

Requer Go 1.26+ (o repositório traz `mise.toml`, que instala a versão correta).

```bash
git clone https://github.com/henriquezani/youtrack-cli.git
cd youtrack-cli
make build          # gera ./bin/youtrack
```

Para deixar no PATH:

```bash
go install ./cmd/youtrack
```

## Autenticação

Você precisa da URL da instância e de um **token permanente**, gerado em
*Profile → Account Security → Authentication → New token...* (escopo YouTrack).

```bash
youtrack auth login --url https://SUAORG.youtrack.cloud --token perm:XXXX
youtrack auth status
```

O token é gravado em `~/.config/youtrack-cli/config.json` com permissão `0600`,
e só depois de ser validado contra a API. Para não deixar rastro no histórico do
shell:

```bash
read -rs YOUTRACK_TOKEN && youtrack auth login --url https://SUAORG.youtrack.cloud
```

Precedência de credenciais: **flag > variável de ambiente > arquivo**.
As variáveis são `YOUTRACK_URL` e `YOUTRACK_TOKEN` — úteis em CI, onde nada é
gravado em disco.

## Uso

`youtrack help` lista a árvore completa de comandos, argumentos e flags.

### Issues

```bash
youtrack mine                              # suas issues em aberto (alias: me)
youtrack mine -p PROJ --all                # incluindo as já resolvidas
youtrack issue list -p PROJ -n 50
youtrack issue list -q "assignee: me #Unresolved Priority: Critical"
youtrack issue view PROJ-123               # campos, descrição e comentários
youtrack issue sync                        # espelha suas issues em arquivos locais
```

O `issue sync` grava as issues atribuídas a você (`assignee: me`) em
`~/.local/share/youtrack-cli/issues/<PROJETO>/<ID>-<slug>.md` — frontmatter com
estado, tipo, prioridade e responsável, mais descrição e comentários. **As
imagens anexadas são baixadas** para `assets/<ID>/` e os caminhos no markdown
são reescritos para apontar para elas; vídeos e arquivos acima de `--max-size`
(10 MB por padrão) ficam apenas como link. Use `--no-images` para pular os
downloads.

O `-q` aceita a mesma sintaxe de busca da interface web do YouTrack.

### Projetos

```bash
youtrack project list          # arquivados ficam ocultos; use --all para ver
```

### Base de conhecimento

```bash
youtrack kb search "termo de busca" -p PROJ -n 10
youtrack kb view PROJ-A-152                # markdown com frontmatter, no stdout
youtrack kb sync                           # espelha a KB em arquivos locais
```

O `kb sync` materializa cada artigo em
`~/.local/share/youtrack-cli/kb/<PROJETO>/<ID>-<slug>.md`, com frontmatter
(`id`, `title`, `project`, `parent`, `url`, `updated`), limpa o HTML de
apresentação que o YouTrack embute no markdown e gera um `INDEX.md` com a
hierarquia completa. É **incremental**: só reescreve o que mudou desde o último
sync.

Isso torna a documentação interna pesquisável em milissegundos:

```bash
grep -ril "conceito" ~/.local/share/youtrack-cli/kb --include='*.md'
```

### Saída para scripts

Todo comando aceita `--json`:

```bash
youtrack mine --json | jq -r '.[] | "\(.idReadable): \(.summary)"'
youtrack kb search "termo" --json | jq -r '.[].idReadable'
```

Listas vazias saem como `[]` (nunca `null`), e erros vão para stderr com exit
code 1.

## Uso com Claude Code

O repositório traz duas skills em `.claude/skills/`:

- **`youtrack-kb`** — consulta a documentação interna: grep no cache local →
  `INDEX.md` para navegar a hierarquia → busca na API como fallback.
- **`youtrack-issues`** — consulta as suas issues: `INDEX.md`, grep, leitura do
  arquivo e **das imagens anexadas**, que ficam em disco e podem ser abertas
  quando os requisitos dependem de uma tela.

Para habilitar em qualquer projeto:

```bash
ln -s "$PWD/.claude/skills/youtrack-kb"     ~/.claude/skills/youtrack-kb
ln -s "$PWD/.claude/skills/youtrack-issues" ~/.claude/skills/youtrack-issues
youtrack kb sync && youtrack issue sync
```

Combinada com o `--json`, ela permite perguntar coisas como "o que é o módulo X?"
ou "quais issues estão comigo?" sem sair do editor.

## Desenvolvimento

O projeto é escrito **por TDD** — todo código de produção nasce de um teste que
falhou primeiro. As regras estão em `CLAUDE.md`, e o plano de evolução em
`PLAN.md`.

```bash
make test      # go test ./...
make race      # go test ./... -race
make lint      # go vet + checagem de gofmt
make build     # ./bin/youtrack
```

Estrutura:

| Pacote | Responsabilidade |
|---|---|
| `cmd/youtrack` | entrypoint |
| `internal/cli` | comandos cobra e formatação de saída |
| `internal/youtrack` | cliente HTTP da REST API |
| `internal/kb` | espelho local da base de conhecimento |
| `internal/issues` | espelho local das suas issues, com anexos |
| `internal/md` | limpeza de markdown e geração de slug |
| `internal/config` | credenciais e precedência |
| `internal/output` | tabela, JSON e truncamento |

Ao adicionar um comando, `youtrack help` se atualiza sozinho a partir da árvore
de comandos — mas os testes-guarda em `internal/cli/help_test.go` exigem `Short`
e descrição em todas as flags. Detalhes em `CLAUDE.md`.
