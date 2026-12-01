package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

func newProjectCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Consulta projetos",
	}
	cmd.AddCommand(newProjectListCmd(o), newProjectFieldsCmd(o))
	return cmd
}

func newProjectListCmd(o *options) *cobra.Command {
	var todos bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lista os projetos visíveis para você",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			projetos, err := client.Projects(cmd.Context(), 0)
			if err != nil {
				return err
			}

			visiveis := make([]youtrack.Project, 0, len(projetos))
			for _, p := range projetos {
				if p.Archived && !todos {
					continue
				}
				visiveis = append(visiveis, p)
			}

			out := cmd.OutOrStdout()
			if o.json {
				return output.JSON(out, visiveis)
			}
			if len(visiveis) == 0 {
				fmt.Fprintln(out, "nenhum projeto encontrado")
				return nil
			}

			linhas := make([][]string, 0, len(visiveis))
			for _, p := range visiveis {
				nome := p.Name
				if p.Archived {
					nome += " (arquivado)"
				}
				linhas = append(linhas, []string{p.ShortName, nome})
			}
			return output.Table(out, []string{"CHAVE", "NOME"}, linhas)
		},
	}

	cmd.Flags().BoolVar(&todos, "all", false, "inclui projetos arquivados")
	return cmd
}
