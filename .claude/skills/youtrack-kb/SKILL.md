---
name: youtrack-kb
description: Consulta a base de conhecimento (Knowledge Base) e as issues do YouTrack via youtrack-cli. Para entender como o sistema funciona na operação (telas, módulos, processos do usuário), lê principalmente a árvore SIIMP → BASE DE CONHECIMENTO (PO-A-1). Use quando precisar entender um conceito, módulo, regra de negócio ou processo documentado internamente, quando o usuário citar um ID de artigo (PROJ-A-123) ou de issue (PROJ-456), ou quando pedir contexto da documentação interna.
---

# Base de conhecimento do YouTrack

A documentação interna vive na Knowledge Base do YouTrack e é espelhada
localmente em **`~/.local/share/youtrack-cli/kb/`** por `youtrack kb sync`.
Prefira sempre o cache local: é instantâneo e não gasta rede.

## Como o sistema funciona: SIIMP → BASE DE CONHECIMENTO

Para entender **operacionalmente** o sistema — o que uma tela faz, como o usuário executa
um processo, o que significa um campo, como um módulo se encaixa no outro — a fonte
principal é a árvore **🛟 BASE DE CONHECIMENTO** (`PO-A-1`), o manual do sistema por
módulo. Comece sempre por ela; o resto da KB só entra se ela não cobrir o assunto.

| Módulo | Artigo |
|---|---|
| Análise & Relatórios | `PO-A-187` |
| Central | `PO-A-198` |
| Comercial | `PO-A-321` |
| Compras | `PO-A-184` |
| Emissão | `PO-A-194` |
| Empresa | `PO-A-314` |
| Financeiro | `PO-A-803` |
| Operacional | `PO-A-299` |
| Opções | `PO-A-172` |
| Pessoas | `PO-A-611` |

A tabela é um atalho; a árvore atual está no `INDEX.md`. Para ver a árvore e buscar só
dentro dela:

```bash
cd ~/.local/share/youtrack-cli/kb
awk '/PO-A-1 🛟/{f=1;print;next} f && /^- /{exit} f' INDEX.md          # árvore inteira
awk '/PO-A-1 🛟/{f=1;next} f && /^- /{exit} f' INDEX.md \
  | grep -o '(PO/[^)]*)' | tr -d '()' | xargs grep -il "termo"         # grep só na árvore
```

O cache ainda guarda a árvore `SUP-A-1`, de mesmo nome, mas ela não existe mais no
YouTrack (`kb view` devolve 404). Não use como fonte.

## Fluxo de busca

Para o funcionamento do sistema, comece pela seção acima. Para o resto — documentação
técnica, regras do time, integrações, notas de release — use a busca geral:

1. **Grep no cache local** — é o caminho padrão:
   ```bash
   grep -ril "termo" ~/.local/share/youtrack-cli/kb --include='*.md' | head -20
   ```
2. **`INDEX.md`** dá o mapa: todos os artigos por projeto, na hierarquia
   pai→filho, com o caminho de cada arquivo. Use para navegar por assunto
   quando não souber o termo exato, e para descobrir quais projetos existem:
   ```bash
   grep -i "assunto" ~/.local/share/youtrack-cli/kb/INDEX.md
   grep "^## " ~/.local/share/youtrack-cli/kb/INDEX.md      # projetos disponíveis
   ```
3. **Leia o arquivo** com Read. Cada um traz frontmatter com `id`, `title`,
   `project`, `parent` e `url` — use a `url` ao citar a fonte para o usuário.
4. **Só se o grep não achar**, use a busca da API, que entende variações que a
   busca literal não pega:
   ```bash
   youtrack kb search "termo" -n 10
   youtrack kb view PROJ-A-123          # markdown completo, direto no stdout
   ```

Artigos cujo título é uma data (`18/08/2026`) costumam ser notas de release.

## Cache desatualizado

O espelho é incremental. Se o assunto parece recente ou não aparece no grep:

```bash
youtrack kb sync      # só reescreve o que mudou desde o último sync
```

## Issues (mesmo CLI)

```bash
youtrack mine                          # minhas issues em aberto
youtrack issue list -p PROJ -q "#Unresolved" -n 20
youtrack issue view PROJ-456           # campos, descrição e comentários
youtrack project list                  # projetos e suas chaves
youtrack project fields WTF            # campos: tipo, obrigatório, padrão, valores (--json traz todos)
youtrack help                          # árvore completa de comandos e flags
```

Qualquer comando aceita `--json`.

### Criar issue

Padrão: projeto `WTF` (N2), `Type` = Análise e `Assignee` = dono do token.
No WTF, `Client` e `Requestor` são obrigatórios e vão por `-f`:

```bash
youtrack issue create -s "Título" --description-file task-card.md \
  -f Client=TRW -f Requestor=me --dry-run   # confere o corpo, não cria
youtrack issue create -s "Título" --description-file task-card.md \
  -f Client=TRW -f Requestor=me             # cria e imprime ID e link
```

`-f Campo=valor` aceita qualquer campo customizado (repita para campo múltiplo);
campo de usuário (Requestor, Assignee) aceita login, e-mail, nome ou trecho do nome,
conferido contra quem o campo aceita — ambíguo lista as opções; `me` é o dono do token; valor de enum é conferido contra
o projeto e o erro lista os válidos. `-t ""` / `-a ""` não enviam Type / Assignee.

## Regras

- Cite o artigo pelo **ID e pela URL** do frontmatter quando basear uma resposta nele.
- Não invente conceito de produto: se a KB não cobre, diga que não encontrou e
  ofereça `youtrack kb search`.
- O conteúdo é **documentação interna** — não reproduza a base em lugares
  públicos (artifacts compartilhados, PRs abertos, issues públicas).
- O único comando que escreve é `issue create`. Rode com `--dry-run` primeiro e só
  crie de verdade quando o usuário mandar — a issue nasce visível para o time.
