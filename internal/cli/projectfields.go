package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

// valoresNaAmostra é quantos valores aceitos a tabela mostra; o --json traz todos.
const valoresNaAmostra = 3

func newProjectFieldsCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "fields <CHAVE>",
		Short: "Lista os campos do projeto: tipo, se é obrigatório, padrão e valores aceitos",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return listaCamposDoProjeto(cmd, o, args[0])
		},
	}
}

func listaCamposDoProjeto(cmd *cobra.Command, o *options, chave string) error {
	client, err := o.client()
	if err != nil {
		return err
	}
	projeto, err := client.ProjectByShortName(cmd.Context(), chave)
	if err != nil {
		return err
	}
	campos, err := client.ProjectFields(cmd.Context(), projeto.ID)
	if err != nil {
		return err
	}
	if o.json {
		return output.JSON(cmd.OutOrStdout(), campos)
	}
	linhas := make([][]string, 0, len(campos))
	for _, c := range campos {
		linhas = append(linhas, linhaDeCampo(c))
	}
	return output.Table(cmd.OutOrStdout(), []string{"CAMPO", "TIPO", "OBRIGATÓRIO", "PADRÃO", "VALORES"}, linhas)
}

func linhaDeCampo(c youtrack.ProjectField) []string {
	obrigatorio := "não"
	if !c.CanBeEmpty {
		obrigatorio = "sim"
	}
	return []string{c.Field.Name, tipoCurto(c), obrigatorio, strings.Join(nomesDosValores(c.DefaultValues), ", "), amostraDeValores(c)}
}

// tipoCurto tira o sufixo da API (EnumProjectCustomField → enum); [] marca campo múltiplo.
func tipoCurto(c youtrack.ProjectField) string {
	tipo := strings.ToLower(strings.TrimSuffix(c.Kind, "ProjectCustomField"))
	if c.Field.FieldType.IsMultiValue {
		tipo += "[]"
	}
	return tipo
}

func amostraDeValores(c youtrack.ProjectField) string {
	if len(c.Bundle.Users) > 0 {
		return fmt.Sprintf("%d usuário(s) — veja --json", len(c.Bundle.Users))
	}
	nomes := nomesDosValores(c.Bundle.Values)
	if len(nomes) <= valoresNaAmostra {
		return strings.Join(nomes, ", ")
	}
	return strings.Join(nomes[:valoresNaAmostra], ", ") + fmt.Sprintf(" … (+%d)", len(nomes)-valoresNaAmostra)
}

func nomesDosValores(valores []youtrack.BundleValue) []string {
	nomes := make([]string, 0, len(valores))
	for _, v := range valores {
		nomes = append(nomes, v.Name)
	}
	return nomes
}
