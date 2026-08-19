package cli

import (
	"github.com/spf13/cobra"
)

// newMineCmd é o atalho para as issues atribuídas a você. É registrado tanto na
// raiz (`youtrack mine`) quanto em `youtrack issue mine`.
func newMineCmd(o *options) *cobra.Command {
	var projeto, query string
	var limite int
	var todas bool

	cmd := &cobra.Command{
		Use:     "mine",
		Aliases: []string{"me"},
		Short:   "Lista as issues atribuídas a você",
		Long: "Atalho para `issue list -q \"assignee: me #Unresolved\"`.\n" +
			"Use --all para incluir as issues já resolvidas.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			partes := []string{"assignee: me"}
			if !todas {
				partes = append(partes, "#Unresolved")
			}
			partes = append(partes, query)

			return listaIssues(cmd, o, montaQuery(projeto, partes...), limite)
		},
	}

	cmd.Flags().StringVarP(&projeto, "project", "p", "", "filtra pela chave do projeto (ex.: KB)")
	cmd.Flags().StringVarP(&query, "query", "q", "", "termos adicionais de busca")
	cmd.Flags().IntVarP(&limite, "limit", "n", 20, "número máximo de issues")
	cmd.Flags().BoolVar(&todas, "all", false, "inclui issues já resolvidas")
	return cmd
}
