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
	// A busca não pede content de propósito: são ~4,6 MB para a base inteira.
	articleListFields = "idReadable,summary,created,updated," +
		"project(shortName,name),parentArticle(idReadable),reporter(login,fullName)"

	articleDetailFields = articleListFields + ",content"
)

// Article é um artigo da base de conhecimento (Knowledge Base).
type Article struct {
	IDReadable string    `json:"idReadable"`
	Summary    string    `json:"summary"`
	Content    string    `json:"content,omitempty"`
	Created    Timestamp `json:"created"`
	Updated    Timestamp `json:"updated"`
	Project    struct {
		ShortName string `json:"shortName"`
		Name      string `json:"name"`
	} `json:"project"`
	ParentArticle struct {
		IDReadable string `json:"idReadable"`
	} `json:"parentArticle"`
	Reporter *User `json:"reporter,omitempty"`
}

// Articles busca artigos pela query de busca do YouTrack (sem o conteúdo).
func (c *Client) Articles(ctx context.Context, query string, top int) ([]Article, error) {
	values := url.Values{"fields": {articleListFields}}
	if q := strings.TrimSpace(query); q != "" {
		values.Set("query", q)
	}
	if top > 0 {
		values.Set("$top", strconv.Itoa(top))
	}

	var artigos []Article
	if err := c.do(ctx, "GET", "/articles", values, nil, &artigos); err != nil {
		return nil, err
	}
	return artigos, nil
}

// Article busca um artigo pelo identificador legível (ex.: KB-A-152), com conteúdo.
func (c *Client) Article(ctx context.Context, id string) (Article, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Article{}, errors.New("informe o identificador do artigo (ex.: KB-A-152)")
	}

	var a Article
	values := url.Values{"fields": {articleDetailFields}}
	err := c.do(ctx, "GET", "/articles/"+url.PathEscape(id), values, nil, &a)
	return a, err
}

// EachArticle percorre todos os artigos com conteúdo, paginando de pagina em
// pagina. Interrompe e propaga o erro se fn falhar.
func (c *Client) EachArticle(ctx context.Context, pagina int, fn func(Article) error) error {
	if pagina <= 0 {
		pagina = 100
	}

	for skip := 0; ; skip += pagina {
		values := url.Values{
			"fields": {articleDetailFields},
			"$top":   {strconv.Itoa(pagina)},
			"$skip":  {strconv.Itoa(skip)},
		}

		var lote []Article
		if err := c.do(ctx, "GET", "/articles", values, nil, &lote); err != nil {
			return err
		}
		if len(lote) == 0 {
			return nil
		}

		for _, a := range lote {
			if err := fn(a); err != nil {
				return fmt.Errorf("processando %s: %w", a.IDReadable, err)
			}
		}

		if len(lote) < pagina {
			return nil
		}
	}
}
