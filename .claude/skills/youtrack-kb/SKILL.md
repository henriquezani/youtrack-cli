---
name: youtrack-kb
description: Consulta a base de conhecimento (Knowledge Base) e as issues do YouTrack via youtrack-cli. Use quando precisar entender um conceito, módulo, regra de negócio ou processo documentado internamente, quando o usuário citar um ID de artigo (PROJ-A-123) ou de issue (PROJ-456), ou quando pedir contexto da documentação interna.
---

# Base de conhecimento do YouTrack

A documentação interna vive na Knowledge Base do YouTrack e é espelhada
localmente em **`~/.local/share/youtrack-cli/kb/`** por `youtrack kb sync`.
Prefira sempre o cache local: é instantâneo e não gasta rede.

## Fluxo de busca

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
youtrack help                          # árvore completa de comandos e flags
```

Qualquer comando aceita `--json`.

## Regras

- Cite o artigo pelo **ID e pela URL** do frontmatter quando basear uma resposta nele.
- Não invente conceito de produto: se a KB não cobre, diga que não encontrou e
  ofereça `youtrack kb search`.
- O conteúdo é **documentação interna** — não reproduza a base em lugares
  públicos (artifacts compartilhados, PRs abertos, issues públicas).
- O CLI é somente-leitura hoje: não existe comando que altere issues ou artigos.
