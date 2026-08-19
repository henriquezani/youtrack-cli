package youtrack

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

const (
	issueListFields = "idReadable,summary,created,updated,resolved," +
		"reporter(login,fullName)," +
		"customFields(name,value(name,login,fullName,text,presentation,minutes))"

	issueDetailFields = issueListFields + ",description," +
		"comments(id,text,created,author(login,fullName))"
)

// Issue é uma issue do YouTrack.
type Issue struct {
	IDReadable   string        `json:"idReadable"`
	Summary      string        `json:"summary"`
	Description  string        `json:"description,omitempty"`
	Created      Timestamp     `json:"created"`
	Updated      Timestamp     `json:"updated"`
	Resolved     Timestamp     `json:"resolved"`
	Reporter     *User         `json:"reporter,omitempty"`
	CustomFields []CustomField `json:"customFields,omitempty"`
	Comments     []Comment     `json:"comments,omitempty"`
}

// Comment é um comentário de issue.
type Comment struct {
	ID      string    `json:"id"`
	Text    string    `json:"text"`
	Created Timestamp `json:"created"`
	Author  *User     `json:"author,omitempty"`
}

// Field devolve o valor formatado de um campo customizado pelo nome.
func (i Issue) Field(name string) string {
	for _, f := range i.CustomFields {
		if strings.EqualFold(f.Name, name) {
			return f.String()
		}
	}
	return ""
}

// Issues busca issues usando a mesma sintaxe de query da interface do YouTrack.
func (c *Client) Issues(ctx context.Context, query string, top int) ([]Issue, error) {
	values := url.Values{"fields": {issueListFields}}
	if q := strings.TrimSpace(query); q != "" {
		values.Set("query", q)
	}
	if top > 0 {
		values.Set("$top", strconv.Itoa(top))
	}

	var issues []Issue
	if err := c.do(ctx, "GET", "/issues", values, nil, &issues); err != nil {
		return nil, err
	}
	return issues, nil
}

// Issue busca uma issue pelo identificador legível (ex.: BE-42).
func (c *Client) Issue(ctx context.Context, id string) (Issue, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Issue{}, errors.New("informe o identificador da issue (ex.: BE-42)")
	}

	var issue Issue
	values := url.Values{"fields": {issueDetailFields}}
	err := c.do(ctx, "GET", "/issues/"+url.PathEscape(id), values, nil, &issue)
	return issue, err
}
