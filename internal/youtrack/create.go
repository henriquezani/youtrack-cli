package youtrack

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// projectLookupTop cobre todos os projetos da instância; sem $top o YouTrack corta em 42.
const projectLookupTop = 500

// ProjectRef aponta o projeto pelo ID interno (ex.: 0-444), que é o que a API aceita.
type ProjectRef struct {
	ID string `json:"id"`
}

// NewIssue é o corpo do POST /issues.
type NewIssue struct {
	Project      ProjectRef        `json:"project"`
	Summary      string            `json:"summary"`
	Description  string            `json:"description,omitempty"`
	CustomFields []IssueFieldValue `json:"customFields,omitempty"`
}

// ProjectByShortName acha o projeto pela chave (ex.: WTF), sem diferenciar caixa.
//
//	p, err := c.ProjectByShortName(ctx, "WTF") // p.ID == "0-444"
func (c *Client) ProjectByShortName(ctx context.Context, shortName string) (Project, error) {
	projetos, err := c.Projects(ctx, projectLookupTop)
	if err != nil {
		return Project{}, err
	}
	for _, p := range projetos {
		if strings.EqualFold(p.ShortName, strings.TrimSpace(shortName)) {
			return p, nil
		}
	}
	return Project{}, fmt.Errorf("projeto %q não encontrado — confira a chave em `youtrack project list`", shortName)
}

// CreateIssue cria a issue e devolve o identificador legível gerado.
//
//	issue, err := c.CreateIssue(ctx, NewIssue{Project: ProjectRef{ID: "0-444"}, Summary: "..."})
func (c *Client) CreateIssue(ctx context.Context, nova NewIssue) (Issue, error) {
	var issue Issue
	query := url.Values{"fields": {"idReadable,summary"}}
	err := c.do(ctx, "POST", "/issues", query, nova, &issue)
	return issue, err
}
