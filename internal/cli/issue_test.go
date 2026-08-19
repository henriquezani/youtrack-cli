package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const issuesJSON = `[
	{"idReadable":"BE-1","summary":"Corrigir login","created":1700000000000,
	 "reporter":{"login":"henrique"},
	 "customFields":[
		{"name":"State","value":{"name":"Open"}},
		{"name":"Assignee","value":{"login":"maria","fullName":"Maria Silva"}}
	 ]}
]`

const issueJSON = `{
	"idReadable":"BE-42","summary":"Timeout no deploy","description":"Passos para reproduzir",
	"created":1700000000000,"reporter":{"login":"henrique","fullName":"Henrique Zani"},
	"customFields":[{"name":"Priority","value":{"name":"Critical"}}],
	"comments":[{"id":"1-1","text":"estou olhando","created":1700000600000,"author":{"login":"maria"}}]
}`

func capturaRequest(body string, path, query, top *string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*path = r.URL.Path
		*query = r.URL.Query().Get("query")
		*top = r.URL.Query().Get("$top")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

func TestIssueList_MontaQuery(t *testing.T) {
	tests := []struct {
		nome  string
		args  []string
		quero string
	}{
		{"so projeto", []string{"issue", "list", "-p", "BE"}, "project: BE"},
		{"projeto e query", []string{"issue", "list", "-p", "BE", "-q", "#Unresolved"}, "project: BE #Unresolved"},
		{"so query", []string{"issue", "list", "-q", "assignee: me"}, "assignee: me"},
		{"sem filtro", []string{"issue", "list"}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			var path, query, top string
			out, err := executaContra(t, capturaRequest(issuesJSON, &path, &query, &top), tt.args...)
			if err != nil {
				t.Fatalf("erro = %v (saída: %s)", err, out)
			}
			if path != "/api/issues" {
				t.Errorf("path = %q", path)
			}
			if query != tt.quero {
				t.Errorf("query = %q, quero %q", query, tt.quero)
			}
		})
	}
}

func TestIssueList_LimitePadraoEFlag(t *testing.T) {
	var path, query, top string
	if _, err := executaContra(t, capturaRequest(issuesJSON, &path, &query, &top), "issue", "list"); err != nil {
		t.Fatal(err)
	}
	if top != "20" {
		t.Errorf("$top padrão = %q, quero 20", top)
	}

	if _, err := executaContra(t, capturaRequest(issuesJSON, &path, &query, &top), "issue", "list", "-n", "5"); err != nil {
		t.Fatal(err)
	}
	if top != "5" {
		t.Errorf("$top = %q, quero 5", top)
	}
}

func TestIssueList_MostraIDEstadoResponsavelResumo(t *testing.T) {
	out, err := executaContra(t, respondeJSON(issuesJSON), "issue", "list", "-p", "BE")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	for _, quero := range []string{"BE-1", "Open", "Maria Silva", "Corrigir login"} {
		if !strings.Contains(out, quero) {
			t.Errorf("saída = %q, quero conter %q", out, quero)
		}
	}
}

func TestIssueList_Vazio_MensagemAmigavelESemErro(t *testing.T) {
	out, err := executaContra(t, respondeJSON(`[]`), "issue", "list", "-p", "BE")
	if err != nil {
		t.Fatalf("erro = %v, quero nil", err)
	}
	if !strings.Contains(strings.ToLower(out), "nenhuma") {
		t.Errorf("saída = %q, quero mensagem de lista vazia", out)
	}
}

func TestIssueList_JSON(t *testing.T) {
	out, err := executaContra(t, respondeJSON(issuesJSON), "issue", "list", "--json")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	var issues []map[string]any
	if err := json.Unmarshal([]byte(out), &issues); err != nil {
		t.Fatalf("saída não é JSON: %v (%q)", err, out)
	}
	if len(issues) != 1 || issues[0]["idReadable"] != "BE-1" {
		t.Errorf("issues = %+v", issues)
	}
}

func TestIssueView_MostraDetalheECommentarios(t *testing.T) {
	var path, query, top string
	out, err := executaContra(t, capturaRequest(issueJSON, &path, &query, &top), "issue", "view", "BE-42")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if path != "/api/issues/BE-42" {
		t.Errorf("path = %q, quero /api/issues/BE-42", path)
	}
	for _, quero := range []string{"BE-42", "Timeout no deploy", "Passos para reproduzir", "Critical", "estou olhando", "maria"} {
		if !strings.Contains(out, quero) {
			t.Errorf("saída = %q, quero conter %q", out, quero)
		}
	}
}

func TestIssueView_SemArgumento_Falha(t *testing.T) {
	out, err := executaContra(t, respondeJSON(issueJSON), "issue", "view")
	if err == nil {
		t.Fatalf("erro = nil, quero erro de argumento (saída: %s)", out)
	}
}

func TestIssueView_JSON(t *testing.T) {
	out, err := executaContra(t, respondeJSON(issueJSON), "issue", "view", "BE-42", "--json")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	var issue map[string]any
	if err := json.Unmarshal([]byte(out), &issue); err != nil {
		t.Fatalf("saída não é JSON: %v (%q)", err, out)
	}
	if issue["idReadable"] != "BE-42" {
		t.Errorf("issue = %+v", issue)
	}
}
