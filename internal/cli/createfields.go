package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

// montadorIssue resolve projeto, campos e o usuário "me" contra a API para montar o corpo.
type montadorIssue struct {
	client *youtrack.Client
	chave  string
	campos []youtrack.ProjectField
	login  string
}

// montaNovaIssue devolve o corpo da criação com projeto e campos customizados resolvidos.
func montaNovaIssue(ctx context.Context, client *youtrack.Client, chave string, pedidos []campoPedido) (youtrack.NewIssue, error) {
	projeto, err := client.ProjectByShortName(ctx, chave)
	if err != nil {
		return youtrack.NewIssue{}, err
	}
	campos, err := client.ProjectFields(ctx, projeto.ID)
	if err != nil {
		return youtrack.NewIssue{}, err
	}
	m := &montadorIssue{client: client, chave: projeto.ShortName, campos: campos}
	nova := youtrack.NewIssue{Project: youtrack.ProjectRef{ID: projeto.ID}}
	for _, p := range pedidos {
		valor, err := m.valorDoCampo(ctx, p)
		if err != nil {
			return youtrack.NewIssue{}, err
		}
		nova.CustomFields = append(nova.CustomFields, valor)
	}
	return nova, nil
}

func (m *montadorIssue) valorDoCampo(ctx context.Context, p campoPedido) (youtrack.IssueFieldValue, error) {
	campo, err := m.campoDoProjeto(p.nome)
	if err != nil {
		return youtrack.IssueFieldValue{}, err
	}
	valores, err := m.resolveUsuarioAtual(ctx, campo, p.valores)
	if err != nil {
		return youtrack.IssueFieldValue{}, err
	}
	return youtrack.BuildFieldValue(campo, valores)
}

func (m *montadorIssue) campoDoProjeto(nome string) (youtrack.ProjectField, error) {
	nomes := make([]string, 0, len(m.campos))
	for _, c := range m.campos {
		if strings.EqualFold(c.Field.Name, strings.TrimSpace(nome)) {
			return c, nil
		}
		nomes = append(nomes, c.Field.Name)
	}
	return youtrack.ProjectField{}, fmt.Errorf("campo %q não existe no projeto %s; campos: %s", nome, m.chave, strings.Join(nomes, ", "))
}

// resolveUsuarioAtual troca "me" pelo login do dono do token nos campos de usuário.
func (m *montadorIssue) resolveUsuarioAtual(ctx context.Context, campo youtrack.ProjectField, valores []string) ([]string, error) {
	if campo.Kind != "UserProjectCustomField" {
		return valores, nil
	}
	resolvidos := make([]string, 0, len(valores))
	for _, v := range valores {
		if !strings.EqualFold(strings.TrimSpace(v), usuarioAtual) {
			resolvidos = append(resolvidos, v)
			continue
		}
		login, err := m.loginAtual(ctx)
		if err != nil {
			return nil, err
		}
		resolvidos = append(resolvidos, login)
	}
	return resolvidos, nil
}

// loginAtual consulta /users/me uma vez só, mesmo com "me" em mais de um campo.
func (m *montadorIssue) loginAtual(ctx context.Context) (string, error) {
	if m.login != "" {
		return m.login, nil
	}
	eu, err := m.client.Me(ctx)
	if err != nil {
		return "", err
	}
	m.login = eu.Login
	return m.login, nil
}
