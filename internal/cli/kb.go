package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/kb"
	"github.com/henriquezani/youtrack-cli/internal/md"
	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

const tituloMaxColunas = 70

func newKBCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "kb",
		Aliases: []string{"article"},
		Short:   "Consulta a base de conhecimento (Knowledge Base)",
	}
	cmd.AddCommand(newKBSearchCmd(o), newKBViewCmd(o), newKBSyncCmd(o))
	return cmd
}

func newKBSearchCmd(o *options) *cobra.Command {
	var projeto string
	var limite int

	cmd := &cobra.Command{
		Use:   "search <termo>...",
		Short: "Busca artigos por texto",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			artigos, err := client.Articles(cmd.Context(), montaQuery(projeto, strings.Join(args, " ")), limite)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if o.json {
				return output.JSON(out, artigos)
			}
			if len(artigos) == 0 {
				fmt.Fprintln(out, "nenhum artigo encontrado")
				return nil
			}

			linhas := make([][]string, 0, len(artigos))
			for _, a := range artigos {
				linhas = append(linhas, []string{
					a.IDReadable,
					a.Project.ShortName,
					output.Truncate(a.Summary, tituloMaxColunas),
				})
			}
			return output.Table(out, []string{"ID", "PROJETO", "TÍTULO"}, linhas)
		},
	}

	cmd.Flags().StringVarP(&projeto, "project", "p", "", "restringe a um projeto (ex.: SUP)")
	cmd.Flags().IntVarP(&limite, "limit", "n", 20, "número máximo de artigos")
	return cmd
}

func newKBViewCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "view <ID>",
		Short: "Mostra um artigo em markdown, pronto para consumo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			artigo, err := client.Article(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if o.json {
				return output.JSON(out, artigo)
			}
			fmt.Fprint(out, renderArtigo(artigo, client.SiteURL()))
			return nil
		},
	}
}

// renderArtigo devolve o artigo em markdown com frontmatter — mesmo formato do
// cache local, para que a saída do comando e o arquivo sincronizado sejam iguais.
func renderArtigo(a youtrack.Article, siteURL string) string {
	var b strings.Builder

	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", a.IDReadable)
	fmt.Fprintf(&b, "title: %s\n", a.Summary)
	fmt.Fprintf(&b, "project: %s\n", a.Project.ShortName)
	if a.ParentArticle.IDReadable != "" {
		fmt.Fprintf(&b, "parent: %s\n", a.ParentArticle.IDReadable)
	}
	fmt.Fprintf(&b, "url: %s/articles/%s\n", strings.TrimSuffix(siteURL, "/"), a.IDReadable)
	if !a.Updated.IsZero() {
		fmt.Fprintf(&b, "updated: %s\n", a.Updated.Format(time.RFC3339))
	}
	b.WriteString("---\n\n")
	b.WriteString(md.Clean(a.Content))
	b.WriteString("\n")

	return b.String()
}

func newKBSyncCmd(o *options) *cobra.Command {
	var dir string
	var pagina int

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Baixa a base de conhecimento como arquivos markdown locais",
		Long: "Materializa os artigos em <dir>/<PROJETO>/<ID>-<slug>.md com frontmatter,\n" +
			"gera um INDEX.md com a hierarquia e só reescreve o que mudou desde o\n" +
			"último sync. Pensado para busca local (grep) por agentes e por você.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			destino := dir
			if destino == "" {
				if destino, err = kb.DefaultDir(); err != nil {
					return err
				}
			}
			if destino == "" {
				return errors.New("diretório de destino vazio")
			}

			store := &kb.Store{Dir: destino, SiteURL: client.SiteURL()}
			ctx := cmd.Context()

			res, err := store.Sync(func(fn func(youtrack.Article) error) error {
				return client.EachArticle(ctx, pagina, fn)
			})
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if o.json {
				return output.JSON(out, map[string]any{
					"dir":       destino,
					"total":     res.Total,
					"escritos":  res.Escritos,
					"ignorados": res.Ignorados,
				})
			}
			fmt.Fprintf(out, "%d artigos em %s (%d atualizados, %d sem mudança)\n",
				res.Total, destino, res.Escritos, res.Ignorados)
			return nil
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "", "diretório de destino (padrão: ~/.local/share/youtrack-cli/kb)")
	cmd.Flags().IntVar(&pagina, "page-size", 100, "artigos por requisição")
	return cmd
}
