package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

func newIssueAttachmentsCmd(o *options) *cobra.Command {
	var dir, trecho string

	cmd := &cobra.Command{
		Use:   "attachments <ID>",
		Short: "Lista os anexos de uma issue (e dos comentários) e baixa com --dir",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}

			anexos, err := client.IssueAttachments(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			anexos = filtraAnexosPorNome(anexos, trecho)

			if dir == "" {
				return listaAnexos(cmd, o, anexos)
			}
			return baixaAnexos(cmd, client, anexos, dir)
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "", "baixa os anexos para este diretório (sem a flag, só lista)")
	cmd.Flags().StringVar(&trecho, "name", "", "só os anexos cujo nome contém o trecho (sem diferenciar maiúsculas)")
	return cmd
}

// filtraAnexosPorNome mantém os anexos cujo nome contém o trecho; trecho vazio mantém todos.
func filtraAnexosPorNome(anexos []youtrack.Attachment, trecho string) []youtrack.Attachment {
	if trecho == "" {
		return anexos
	}
	var filtrados []youtrack.Attachment
	for _, a := range anexos {
		if strings.Contains(strings.ToLower(a.Name), strings.ToLower(trecho)) {
			filtrados = append(filtrados, a)
		}
	}
	return filtrados
}

func listaAnexos(cmd *cobra.Command, o *options, anexos []youtrack.Attachment) error {
	out := cmd.OutOrStdout()
	if o.json {
		return output.JSON(out, anexos)
	}

	linhas := make([][]string, 0, len(anexos))
	for _, a := range anexos {
		linhas = append(linhas, []string{a.Name, strconv.FormatInt(a.Size, 10), a.MimeType})
	}
	return output.Table(out, []string{"NOME", "BYTES", "TIPO"}, linhas)
}

func baixaAnexos(cmd *cobra.Command, client *youtrack.Client, anexos []youtrack.Attachment, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("criando o diretório %q: %w", dir, err)
	}

	for _, a := range anexos {
		destino, err := gravaAnexo(cmd, client, a, dir)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), destino)
	}
	return nil
}

// gravaAnexo baixa um anexo e grava em dir com o nome base dele — o nome vem da API e
// pode trazer "../", então só o nome base entra no caminho.
func gravaAnexo(cmd *cobra.Command, client *youtrack.Client, a youtrack.Attachment, dir string) (string, error) {
	conteudo, err := client.Download(cmd.Context(), a.URL)
	if err != nil {
		return "", fmt.Errorf("baixando o anexo %q: %w", a.Name, err)
	}

	destino := filepath.Join(dir, filepath.Base(a.Name))
	if err := os.WriteFile(destino, conteudo, 0o644); err != nil {
		return "", fmt.Errorf("gravando %q: %w", destino, err)
	}
	return destino, nil
}
