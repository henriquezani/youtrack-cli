package youtrack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIssues_EnviaQueryFieldsETop(t *testing.T) {
	var gotPath, gotQuery, gotFields, gotRawQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query().Get("query")
		gotFields = r.URL.Query().Get("fields")
		gotRawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`[
			{"idReadable":"BE-1","summary":"Corrigir login","created":1700000000000,
			 "reporter":{"login":"henrique","fullName":"Henrique Zani"},
			 "customFields":[{"name":"State","value":{"name":"Open"}}]}
		]`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	issues, err := c.Issues(context.Background(), "project: BE #Unresolved", 25)
	if err != nil {
		t.Fatalf("Issues() erro = %v", err)
	}

	if gotPath != "/api/issues" {
		t.Errorf("path = %q, quero /api/issues", gotPath)
	}
	if gotQuery != "project: BE #Unresolved" {
		t.Errorf("query = %q", gotQuery)
	}
	if !strings.Contains(gotFields, "idReadable") || !strings.Contains(gotFields, "customFields") {
		t.Errorf("fields = %q, quero idReadable e customFields", gotFields)
	}
	if !strings.Contains(gotRawQuery, "$top=25") {
		t.Errorf("query = %q, quero conter $top=25", gotRawQuery)
	}

	if len(issues) != 1 {
		t.Fatalf("len(issues) = %d, quero 1", len(issues))
	}
	if issues[0].IDReadable != "BE-1" || issues[0].Summary != "Corrigir login" {
		t.Errorf("issues[0] = %+v", issues[0])
	}
	if issues[0].Reporter.Login != "henrique" {
		t.Errorf("reporter = %+v", issues[0].Reporter)
	}
	if issues[0].Created.IsZero() {
		t.Error("Created não foi convertido do epoch em milissegundos")
	}
}

func TestIssues_QueryVazia_NaoEnviaParametroQuery(t *testing.T) {
	var temQuery bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, temQuery = r.URL.Query()["query"]
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	if _, err := c.Issues(context.Background(), "", 10); err != nil {
		t.Fatalf("Issues() erro = %v", err)
	}
	if temQuery {
		t.Error("parâmetro query foi enviado vazio, quero omitido")
	}
}

func TestIssue_BuscaPorIDReadable_IncluiDescricaoEComentarios(t *testing.T) {
	var gotPath, gotFields string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotFields = r.URL.Query().Get("fields")
		_, _ = w.Write([]byte(`{
			"idReadable":"BE-42","summary":"Timeout no deploy","description":"Passos para reproduzir",
			"created":1700000000000,
			"reporter":{"login":"henrique"},
			"customFields":[{"name":"Priority","value":{"name":"Critical"}}],
			"comments":[{"id":"1-1","text":"olhando","created":1700000600000,"author":{"login":"maria"}}]
		}`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	issue, err := c.Issue(context.Background(), "BE-42")
	if err != nil {
		t.Fatalf("Issue() erro = %v", err)
	}

	if gotPath != "/api/issues/BE-42" {
		t.Errorf("path = %q, quero /api/issues/BE-42", gotPath)
	}
	if !strings.Contains(gotFields, "description") || !strings.Contains(gotFields, "comments") {
		t.Errorf("fields = %q, quero description e comments", gotFields)
	}
	if issue.Description != "Passos para reproduzir" {
		t.Errorf("Description = %q", issue.Description)
	}
	if len(issue.Comments) != 1 || issue.Comments[0].Author.Login != "maria" {
		t.Errorf("Comments = %+v", issue.Comments)
	}
}

func TestIssue_IDVazio_NaoChamaAPI(t *testing.T) {
	var chamou bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamou = true
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	if _, err := c.Issue(context.Background(), ""); err == nil {
		t.Error("Issue(\"\") erro = nil, quero erro de validação")
	}
	if chamou {
		t.Error("chamou a API com ID vazio")
	}
}

func TestCustomFieldValue_Polimorfico(t *testing.T) {
	tests := []struct {
		nome  string
		json  string
		quero string
	}{
		{"enum/state", `{"name":"In Progress"}`, "In Progress"},
		{"usuario", `{"login":"maria","fullName":"Maria Silva"}`, "Maria Silva"},
		{"usuario sem nome completo", `{"login":"maria"}`, "maria"},
		{"periodo", `{"minutes":120,"presentation":"2h"}`, "2h"},
		{"texto", `{"text":"nota livre"}`, "nota livre"},
		{"multivalor", `[{"name":"backend"},{"name":"urgente"}]`, "backend, urgente"},
		{"string", `"solto"`, "solto"},
		{"numero", `42`, "42"},
		{"booleano", `true`, "true"},
		{"nulo", `null`, ""},
		{"lista vazia", `[]`, ""},
		{"objeto desconhecido", `{"id":"1-2"}`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			cf := CustomField{Name: "campo", Value: []byte(tt.json)}
			if got := cf.String(); got != tt.quero {
				t.Errorf("String() = %q, quero %q", got, tt.quero)
			}
		})
	}
}

func TestCustomFieldValue_NaoDaPanicComValorInvalido(t *testing.T) {
	cf := CustomField{Name: "campo", Value: []byte(`{quebrado`)}
	if got := cf.String(); got != "" {
		t.Errorf("String() = %q, quero string vazia", got)
	}
}
