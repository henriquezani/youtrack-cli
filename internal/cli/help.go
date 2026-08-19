package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// newHelpCmd substitui o help padrão do cobra: sem argumentos, despeja a árvore
// inteira de comandos e flags de uma vez (útil para consulta rápida e para
// agentes); com argumentos, mostra a ajuda daquele comando.
func newHelpCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:   "help [comando]",
		Short: "Mostra todos os comandos e flags disponíveis",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				fmt.Fprint(cmd.OutOrStdout(), helpCompleto(root))
				return nil
			}

			alvo, _, err := root.Find(args)
			if err != nil || alvo == nil || alvo == root {
				return fmt.Errorf("comando desconhecido: %s", strings.Join(args, " "))
			}
			return alvo.Help()
		},
	}
}

// helpCompleto renderiza a árvore de comandos com as flags de cada um.
func helpCompleto(root *cobra.Command) string {
	var b strings.Builder

	fmt.Fprintf(&b, "%s — %s\n\n", root.Name(), root.Short)
	b.WriteString("USO\n")
	fmt.Fprintf(&b, "  %s <comando> [subcomando] [flags]\n\n", root.Name())

	b.WriteString("FLAGS GLOBAIS (valem para qualquer comando)\n")
	b.WriteString(indenta(root.PersistentFlags().FlagUsages(), "  "))

	b.WriteString("\nCOMANDOS\n")
	escreveComandos(&b, root, "")

	b.WriteString("\nCREDENCIAIS\n")
	b.WriteString("  Precedência: flag > variável de ambiente > arquivo de configuração.\n")
	b.WriteString("  Variáveis: YOUTRACK_URL, YOUTRACK_TOKEN.\n")
	fmt.Fprintf(&b, "  Arquivo: ~/.config/youtrack-cli/config.json (gravado por `%s auth login`).\n", root.Name())

	fmt.Fprintf(&b, "\nDetalhe de um comando: `%s help <comando>` ou `%s <comando> --help`.\n", root.Name(), root.Name())
	return b.String()
}

func escreveComandos(b *strings.Builder, cmd *cobra.Command, prefixo string) {
	for _, filho := range cmd.Commands() {
		if !filho.IsAvailableCommand() || filho.Name() == "help" || filho.Name() == "completion" {
			continue
		}

		caminho := strings.TrimSpace(prefixo + " " + filho.Name())

		b.WriteString("\n  ")
		b.WriteString(caminho)
		if len(filho.Aliases) > 0 {
			fmt.Fprintf(b, " (ou: %s)", strings.Join(filho.Aliases, ", "))
		}
		if args := argumentosDe(filho); args != "" {
			fmt.Fprintf(b, " %s", args)
		}
		if filho.Short != "" {
			fmt.Fprintf(b, "\n      %s", filho.Short)
		}
		b.WriteString("\n")

		if uso := filho.LocalFlags().FlagUsages(); strings.TrimSpace(uso) != "" {
			b.WriteString(indenta(uso, "    "))
		}

		escreveComandos(b, filho, caminho)
	}
}

// argumentosDe extrai a parte de argumentos do campo Use (ex.: "view <ID>" → "<ID>").
func argumentosDe(cmd *cobra.Command) string {
	partes := strings.SplitN(strings.TrimSpace(cmd.Use), " ", 2)
	if len(partes) < 2 {
		return ""
	}
	return strings.TrimSpace(partes[1])
}

func indenta(texto, prefixo string) string {
	var b strings.Builder

	for _, linha := range strings.Split(strings.TrimRight(texto, "\n"), "\n") {
		if strings.TrimSpace(linha) == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString(prefixo + strings.TrimRight(linha, " ") + "\n")
	}
	return b.String()
}
