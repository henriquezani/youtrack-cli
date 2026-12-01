package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/output"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

// usuarioAtual é o valor que, num campo de usuário, vira o login do dono do token.
const usuarioAtual = "me"

// issueCreateFlags são as flags de `issue create`.
type issueCreateFlags struct {
	projeto, resumo, descricao, arquivoDescricao string
	tipo, responsavel                            string
	campos                                       []string
	dryRun                                       bool
}

// campoPedido é um campo customizado com os valores pedidos na linha de comando.
type campoPedido struct {
	nome    string
	valores []string
}

func newIssueCreateCmd(o *options) *cobra.Command {
	f := &issueCreateFlags{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Cria uma issue (padrão: projeto WTF, Type Análise, Assignee você)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return criaIssue(cmd, o, f)
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&f.resumo, "summary", "s", "", "título da issue (obrigatório)")
	flags.StringVarP(&f.projeto, "project", "p", "WTF", "chave do projeto")
	flags.StringVarP(&f.descricao, "description", "d", "", "descrição em markdown")
	flags.StringVar(&f.arquivoDescricao, "description-file", "", "lê a descrição de um arquivo markdown (ex.: task-card.md)")
	flags.StringVarP(&f.tipo, "type", "t", "Análise", "campo Type; vazio não envia o campo")
	flags.StringVarP(&f.responsavel, "assignee", "a", usuarioAtual, "login do Assignee; me é o dono do token, vazio não envia")
	flags.StringArrayVarP(&f.campos, "field", "f", nil, "campo customizado Nome=valor, repetível (ex.: -f Client=TRW -f Requestor=me)")
	flags.BoolVar(&f.dryRun, "dry-run", false, "imprime o corpo do POST em JSON e não cria a issue")
	return cmd
}

func criaIssue(cmd *cobra.Command, o *options, f *issueCreateFlags) error {
	if strings.TrimSpace(f.resumo) == "" {
		return errors.New("informe o título com --summary (-s)")
	}
	descricao, err := f.leDescricao()
	if err != nil {
		return err
	}
	pedidos, err := f.camposPedidos()
	if err != nil {
		return err
	}
	client, err := o.client()
	if err != nil {
		return err
	}
	nova, err := montaNovaIssue(cmd.Context(), client, f.projeto, pedidos)
	if err != nil {
		return err
	}
	nova.Summary, nova.Description = strings.TrimSpace(f.resumo), descricao
	return publicaIssue(cmd, o, client, nova, f.dryRun)
}

// publicaIssue envia a issue (ou só imprime o corpo, no --dry-run) e mostra o resultado.
func publicaIssue(cmd *cobra.Command, o *options, client *youtrack.Client, nova youtrack.NewIssue, dryRun bool) error {
	out := cmd.OutOrStdout()
	if dryRun {
		return output.JSON(out, nova)
	}
	issue, err := client.CreateIssue(cmd.Context(), nova)
	if err != nil {
		return err
	}
	if o.json {
		return output.JSON(out, issue)
	}
	fmt.Fprintf(out, "%s criada: %s\n%s/issue/%s\n", issue.IDReadable, issue.Summary, client.SiteURL(), issue.IDReadable)
	return nil
}

func (f *issueCreateFlags) leDescricao() (string, error) {
	if f.arquivoDescricao == "" {
		return f.descricao, nil
	}
	if f.descricao != "" {
		return "", errors.New("use --description ou --description-file, não os dois")
	}
	conteudo, err := os.ReadFile(f.arquivoDescricao)
	if err != nil {
		return "", fmt.Errorf("lendo a descrição: %w", err)
	}
	return string(conteudo), nil
}

// camposPedidos junta os -f com Type e Assignee; um -f do mesmo campo vence o atalho.
func (f *issueCreateFlags) camposPedidos() ([]campoPedido, error) {
	var pedidos []campoPedido
	for _, par := range f.campos {
		nome, valor, ok := strings.Cut(par, "=")
		if !ok || strings.TrimSpace(nome) == "" {
			return nil, fmt.Errorf("campo %q sem valor; esperado Nome=valor (ex.: Client=TRW)", par)
		}
		pedidos = acrescentaValor(pedidos, strings.TrimSpace(nome), valor)
	}
	pedidos = acrescentaAtalho(pedidos, "Type", f.tipo)
	return acrescentaAtalho(pedidos, "Assignee", f.responsavel), nil
}

// acrescentaValor soma o valor ao campo já pedido (campo múltiplo) ou abre um novo.
func acrescentaValor(pedidos []campoPedido, nome, valor string) []campoPedido {
	for i := range pedidos {
		if strings.EqualFold(pedidos[i].nome, nome) {
			pedidos[i].valores = append(pedidos[i].valores, valor)
			return pedidos
		}
	}
	return append(pedidos, campoPedido{nome: nome, valores: []string{valor}})
}

// acrescentaAtalho aplica --type/--assignee só se vierem preenchidos e sem -f do mesmo campo.
func acrescentaAtalho(pedidos []campoPedido, nome, valor string) []campoPedido {
	if strings.TrimSpace(valor) == "" {
		return pedidos
	}
	for _, p := range pedidos {
		if strings.EqualFold(p.nome, nome) {
			return pedidos
		}
	}
	return append(pedidos, campoPedido{nome: nome, valores: []string{valor}})
}
