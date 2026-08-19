---
name: youtrack-issues
description: Consulta as issues do YouTrack atribuídas ao usuário via youtrack-cli, a partir de um cache local com descrições, comentários e imagens. Use quando o usuário perguntar sobre o próprio trabalho ("minhas issues", "o que eu tenho para fazer", "no que estou trabalhando"), quando citar um ID de issue (PROJ-123), ou quando pedir o contexto/requisitos de uma tarefa antes de implementar.
---

# Minhas issues no YouTrack

As issues atribuídas ao usuário são espelhadas em
**`~/.local/share/youtrack-cli/issues/`** por `youtrack issue sync`, com
descrição, comentários e **as imagens anexadas em disco**.

## Fluxo

1. **`INDEX.md`** lista todas as issues por projeto, com estado e caminho:
   ```bash
   cat ~/.local/share/youtrack-cli/issues/INDEX.md
   ```
2. **Grep** quando procurar por assunto:
   ```bash
   grep -ril "termo" ~/.local/share/youtrack-cli/issues --include='*.md'
   ```
3. **Read no arquivo** da issue. O frontmatter traz `id`, `state`, `type`,
   `priority`, `assignee`, `reporter`, `created`, `updated` e a `url` original.
4. **Leia as imagens.** Screenshots e mockups ficam em
   `<PROJETO>/assets/<ID>/` e os caminhos já estão reescritos no markdown.
   Quando os requisitos dependerem de uma tela (layout, campo, mensagem de
   erro), abra a imagem com Read — muitas vezes o detalhe que falta no texto
   está nela.

## Cache desatualizado

```bash
youtrack issue sync          # padrão: assignee: me, com imagens
youtrack issue sync -p PROJ  # ou -q "State: {In Progress}"
```

Sincronize antes de responder se o usuário mencionar uma issue nova, ou se o
`updated` do arquivo parecer antigo demais para a pergunta.

## Consulta ao vivo (sem cache)

```bash
youtrack mine                          # issues em aberto
youtrack mine -q "State: {In Progress}"
youtrack issue list -q "assignee: me or Tester: me" -n 20
youtrack issue view PROJ-123           # detalhe direto da API
youtrack help                          # árvore completa de comandos
```

Estados variam por projeto — há bundles em inglês (`In Progress`) e em
português (`Em Progresso`, `Em Desenvolvimento`). Use `{}` em valores com
espaço, e vírgula para OU.

## Regras

- Ao trabalhar numa tarefa, **leia a issue antes de propor implementação** —
  descrição e comentários costumam conter critérios de aceite e decisões.
- Cite a issue pelo **ID e pela `url`** do frontmatter.
- `assignee: me` cobre só onde o usuário é responsável; onde ele é `Tester` ou
  `Requestor` não entra no cache padrão.
- O conteúdo é **interno** — não reproduza em lugares públicos.
- O CLI é somente-leitura: não existe comando que altere issues.
