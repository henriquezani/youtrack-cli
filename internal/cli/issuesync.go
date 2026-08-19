package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/issues"
	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

func newIssueSyncCmd(o *options) *cobra.Command {
	var dir, projeto, query string
	var pagina, maxSizeMB int
	var semImagens bool

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Baixa as suas issues como arquivos markdown locais",
		Long: "Materializa as issues em <dir>/<PROJETO>/<ID>-<slug>.md com frontmatter,\n" +
			"baixa as imagens anexadas para assets/<ID>/ e gera um INDEX.md.\n" +
			"Por padrão sincroniza `assignee: me`; só reescreve o que mudou.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			destino := dir
			if destino == "" {
				if destino, err = issues.DefaultDir(); err != nil {
					return err
				}
			}
			if destino == "" {
				return errors.New("diretório de destino vazio")
			}

			ctx := cmd.Context()
			store := &issues.Store{
				Dir:     destino,
				SiteURL: client.SiteURL(),
				MaxSize: int64(maxSizeMB) << 20,
			}
			if !semImagens {
				store.Download = func(caminho string) ([]byte, error) {
					return client.Download(ctx, caminho)
				}
			}

			busca := montaQuery(projeto, "assignee: me", query)
			res, err := store.Sync(func(fn func(youtrack.Issue) error) error {
				return client.EachIssue(ctx, busca, pagina, fn)
			})
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if o.json {
				return output.JSON(out, map[string]any{
					"dir":       destino,
					"query":     busca,
					"total":     res.Total,
					"escritos":  res.Escritos,
					"ignorados": res.Ignorados,
					"anexos":    res.Anexos,
				})
			}
			fmt.Fprintf(out, "%d issues em %s (%d atualizadas, %d sem mudança, %d imagens)\n",
				res.Total, destino, res.Escritos, res.Ignorados, res.Anexos)
			return nil
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "", "diretório de destino (padrão: ~/.local/share/youtrack-cli/issues)")
	cmd.Flags().StringVarP(&projeto, "project", "p", "", "restringe a um projeto (ex.: BE)")
	cmd.Flags().StringVarP(&query, "query", "q", "", "termos adicionais de busca")
	cmd.Flags().BoolVar(&semImagens, "no-images", false, "não baixa as imagens anexadas")
	cmd.Flags().IntVar(&maxSizeMB, "max-size", 10, "tamanho máximo de imagem baixada, em MB")
	cmd.Flags().IntVar(&pagina, "page-size", 100, "issues por requisição")
	return cmd
}
