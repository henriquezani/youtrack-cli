package youtrack

import (
	"context"
	"net/url"
	"strconv"
)

const projectFields = "id,name,shortName,archived"

// Project é um projeto visível para o usuário autenticado.
type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
	Archived  bool   `json:"archived"`
}

// Projects lista os projetos, limitados a top resultados.
func (c *Client) Projects(ctx context.Context, top int) ([]Project, error) {
	query := url.Values{"fields": {projectFields}}
	if top > 0 {
		query.Set("$top", strconv.Itoa(top))
	}

	var projects []Project
	if err := c.do(ctx, "GET", "/admin/projects", query, nil, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}
