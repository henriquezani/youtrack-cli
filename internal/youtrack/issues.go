package youtrack

import (
	"context"
	"errors"
	"fmt"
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

	// Campos do sync local: inclui projeto e anexos (da issue e dos comentários).
	issueSyncFields = issueDetailFields + ",project(shortName,name)," +
		attachmentFields + "," +
		"comments(id,text,created,author(login,fullName)," + attachmentFields + ")"

	attachmentFields = "attachments(name,size,mimeType,url)"
)

// Attachment é um arquivo anexado a uma issue ou comentário.
type Attachment struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
	// URL é relativa à instância (ex.: /api/files/8-1?sign=...).
	URL string `json:"url"`
}

// IsImage diz se o anexo é uma imagem — o único tipo que o sync baixa por padrão.
func (a Attachment) IsImage() bool {
	return strings.HasPrefix(a.MimeType, "image/")
}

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
	Attachments  []Attachment  `json:"attachments,omitempty"`
	Project      struct {
		ShortName string `json:"shortName"`
		Name      string `json:"name"`
	} `json:"project"`
}

// Comment é um comentário de issue.
type Comment struct {
	ID          string       `json:"id"`
	Text        string       `json:"text"`
	Created     Timestamp    `json:"created"`
	Author      *User        `json:"author,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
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
	id, err := requireIssueID(id)
	if err != nil {
		return Issue{}, err
	}

	var issue Issue
	values := url.Values{"fields": {issueDetailFields}}
	err = c.do(ctx, "GET", "/issues/"+url.PathEscape(id), values, nil, &issue)
	return issue, err
}

// requireIssueID limpa o identificador legível e recusa o vazio antes de chamar a API.
//
//	id, err := requireIssueID(" BE-42 ") // "BE-42", nil
func requireIssueID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", errors.New("informe o identificador da issue (ex.: BE-42)")
	}
	return id, nil
}

// EachIssue percorre todas as issues da query com os campos do sync local,
// paginando. Interrompe e propaga o erro se fn falhar.
func (c *Client) EachIssue(ctx context.Context, query string, pagina int, fn func(Issue) error) error {
	if pagina <= 0 {
		pagina = 100
	}

	for skip := 0; ; skip += pagina {
		values := url.Values{
			"fields": {issueSyncFields},
			"$top":   {strconv.Itoa(pagina)},
			"$skip":  {strconv.Itoa(skip)},
		}
		if q := strings.TrimSpace(query); q != "" {
			values.Set("query", q)
		}

		var lote []Issue
		if err := c.do(ctx, "GET", "/issues", values, nil, &lote); err != nil {
			return err
		}
		if len(lote) == 0 {
			return nil
		}

		for _, i := range lote {
			if err := fn(i); err != nil {
				return fmt.Errorf("processando %s: %w", i.IDReadable, err)
			}
		}

		if len(lote) < pagina {
			return nil
		}
	}
}
