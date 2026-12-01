package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

const resumoMaxColunas = 60

func newIssueCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "issue",
		Short: "Consulta issues",
	}
	cmd.AddCommand(newIssueListCmd(o), newIssueViewCmd(o), newMineCmd(o), newIssueSyncCmd(o), newIssueAttachmentsCmd(o), newIssueCreateCmd(o))
	return cmd
}

func newIssueListCmd(o *options) *cobra.Command {
	var projeto, query string
	var limite int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lista issues usando a sintaxe de busca do YouTrack",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listaIssues(cmd, o, montaQuery(projeto, query), limite)
		},
	}

	cmd.Flags().StringVarP(&projeto, "project", "p", "", "filtra pela chave do projeto (ex.: BE)")
	cmd.Flags().StringVarP(&query, "query", "q", "", "query no formato do YouTrack (ex.: \"#Unresolved\")")
	cmd.Flags().IntVarP(&limite, "limit", "n", 20, "número máximo de issues")
	return cmd
}

// montaQuery combina o filtro de projeto com as demais partes da query.
func montaQuery(projeto string, partes ...string) string {
	termos := make([]string, 0, len(partes)+1)
	if p := strings.TrimSpace(projeto); p != "" {
		termos = append(termos, "project: "+p)
	}
	for _, parte := range partes {
		if q := strings.TrimSpace(parte); q != "" {
			termos = append(termos, q)
		}
	}
	return strings.Join(termos, " ")
}

// listaIssues busca e renderiza uma lista de issues — usado por `issue list` e `mine`.
func listaIssues(cmd *cobra.Command, o *options, query string, limite int) error {
	client, err := o.client()
	if err != nil {
		return err
	}

	issues, err := client.Issues(cmd.Context(), query, limite)
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if o.json {
		return output.JSON(out, issues)
	}
	if len(issues) == 0 {
		fmt.Fprintln(out, "nenhuma issue encontrada")
		return nil
	}

	linhas := make([][]string, 0, len(issues))
	for _, i := range issues {
		linhas = append(linhas, []string{
			i.IDReadable,
			i.Field("State"),
			i.Field("Assignee"),
			output.Truncate(i.Summary, resumoMaxColunas),
		})
	}
	return output.Table(out, []string{"ID", "ESTADO", "RESPONSÁVEL", "RESUMO"}, linhas)
}

func newIssueViewCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "view <ID>",
		Short: "Mostra o detalhe de uma issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			issue, err := client.Issue(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if o.json {
				return output.JSON(out, issue)
			}
			escreveIssue(cmd, issue)
			return nil
		},
	}
}

func escreveIssue(cmd *cobra.Command, issue youtrack.Issue) {
	out := cmd.OutOrStdout()

	fmt.Fprintf(out, "%s  %s\n", issue.IDReadable, issue.Summary)
	if issue.Reporter != nil {
		fmt.Fprintf(out, "criada por %s em %s\n", nomeUsuario(issue.Reporter), formataData(issue.Created))
	}

	for _, f := range issue.CustomFields {
		if valor := f.String(); valor != "" {
			fmt.Fprintf(out, "%s: %s\n", f.Name, valor)
		}
	}

	if issue.Description != "" {
		fmt.Fprintf(out, "\n%s\n", issue.Description)
	}

	if len(issue.Comments) > 0 {
		fmt.Fprintf(out, "\ncomentários (%d):\n", len(issue.Comments))
		for _, c := range issue.Comments {
			fmt.Fprintf(out, "\n  %s em %s\n", nomeUsuario(c.Author), formataData(c.Created))
			for _, linha := range strings.Split(strings.TrimRight(c.Text, "\n"), "\n") {
				fmt.Fprintf(out, "  %s\n", linha)
			}
		}
	}
}

func nomeUsuario(u *youtrack.User) string {
	if u == nil {
		return "desconhecido"
	}
	if u.FullName != "" {
		return u.FullName
	}
	return u.Login
}

func formataData(t youtrack.Timestamp) string {
	if t.IsZero() {
		return "-"
	}
	return t.Local().Format(time.RFC1123)
}
