package youtrack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const artigoJSON = `{
	"idReadable":"KB-A-152","summary":"[MÓDULO] Gestão de Pedidos",
	"content":"# INTRODUÇÃO\n\nO módulo é responsável por...",
	"created":1700000000000,"updated":1787056973347,
	"project":{"shortName":"KB","name":"Acme"},
	"parentArticle":{"idReadable":"KB-A-1150"},
	"reporter":{"login":"julia","fullName":"Julia Martim"}
}`

func TestArticles_BuscaComQueryEFields(t *testing.T) {
	var gotPath, gotQuery, gotFields, gotRaw string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotRaw = r.URL.Path, r.URL.RawQuery
		gotQuery = r.URL.Query().Get("query")
		gotFields = r.URL.Query().Get("fields")
		_, _ = w.Write([]byte("[" + artigoJSON + "]"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	artigos, err := c.Articles(context.Background(), "project: KB carga", 10)
	if err != nil {
		t.Fatalf("Articles() erro = %v", err)
	}

	if gotPath != "/api/articles" {
		t.Errorf("path = %q, quero /api/articles", gotPath)
	}
	if gotQuery != "project: KB carga" {
		t.Errorf("query = %q", gotQuery)
	}
	if !strings.Contains(gotFields, "idReadable") || !strings.Contains(gotFields, "summary") {
		t.Errorf("fields = %q", gotFields)
	}
	if strings.Contains(gotFields, "content") {
		t.Error("a busca não deve pedir content: são 4,6 MB para 2.300 artigos")
	}
	if !strings.Contains(gotRaw, "$top=10") {
		t.Errorf("query = %q, quero $top=10", gotRaw)
	}

	if len(artigos) != 1 {
		t.Fatalf("len = %d, quero 1", len(artigos))
	}
	a := artigos[0]
	if a.IDReadable != "KB-A-152" || a.Project.ShortName != "KB" || a.ParentArticle.IDReadable != "KB-A-1150" {
		t.Errorf("artigo = %+v", a)
	}
	if a.Updated.IsZero() {
		t.Error("Updated não foi convertido")
	}
}

func TestArticle_BuscaUmComConteudo(t *testing.T) {
	var gotPath, gotFields string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotFields = r.URL.Path, r.URL.Query().Get("fields")
		_, _ = w.Write([]byte(artigoJSON))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	a, err := c.Article(context.Background(), "KB-A-152")
	if err != nil {
		t.Fatalf("Article() erro = %v", err)
	}
	if gotPath != "/api/articles/KB-A-152" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotFields, "content") {
		t.Errorf("fields = %q, quero content", gotFields)
	}
	if !strings.Contains(a.Content, "INTRODUÇÃO") {
		t.Errorf("Content = %q", a.Content)
	}
}

func TestArticle_IDVazio_NaoChamaAPI(t *testing.T) {
	var chamou bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamou = true
		_, _ = w.Write([]byte(artigoJSON))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")
	if _, err := c.Article(context.Background(), "  "); err == nil {
		t.Error("erro = nil, quero validação de ID vazio")
	}
	if chamou {
		t.Error("chamou a API com ID vazio")
	}
}

func TestEachArticle_PaginaAteAcabarEIncluiConteudo(t *testing.T) {
	var pedidos []string
	total := 250

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos = append(pedidos, r.URL.RawQuery)
		if !strings.Contains(r.URL.Query().Get("fields"), "content") {
			t.Error("sync precisa de content")
		}

		skip := r.URL.Query().Get("$skip")
		top := r.URL.Query().Get("$top")
		if top != "100" {
			t.Errorf("$top = %q, quero 100", top)
		}

		restante := total
		switch skip {
		case "", "0":
			restante = 100
		case "100":
			restante = 100
		case "200":
			restante = 50
		default:
			restante = 0
		}

		itens := make([]string, 0, restante)
		for i := 0; i < restante; i++ {
			itens = append(itens, artigoJSON)
		}
		_, _ = w.Write([]byte("[" + strings.Join(itens, ",") + "]"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	var vistos int
	err := c.EachArticle(context.Background(), 100, func(a Article) error {
		vistos++
		return nil
	})
	if err != nil {
		t.Fatalf("EachArticle() erro = %v", err)
	}
	if vistos != total {
		t.Errorf("artigos = %d, quero %d", vistos, total)
	}
	// Lote menor que a página significa fim da lista: não deve haver request extra.
	if len(pedidos) != 3 {
		t.Errorf("requests = %d, quero 3 (para no lote parcial, sem round-trip extra)", len(pedidos))
	}
}

func TestEachArticle_PropagaErroDoCallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[" + artigoJSON + "]"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	erroEsperado := context.Canceled
	err := c.EachArticle(context.Background(), 100, func(Article) error { return erroEsperado })
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Errorf("erro = %v, quero o erro do callback", err)
	}
}
