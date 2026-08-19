package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMine_MontaQuery(t *testing.T) {
	tests := []struct {
		nome  string
		args  []string
		quero string
	}{
		{"padrao: minhas issues em aberto", []string{"mine"}, "assignee: me #Unresolved"},
		{"alias me", []string{"me"}, "assignee: me #Unresolved"},
		{"como subcomando de issue", []string{"issue", "mine"}, "assignee: me #Unresolved"},
		{"com all inclui resolvidas", []string{"mine", "--all"}, "assignee: me"},
		{"filtrando projeto", []string{"mine", "-p", "KB"}, "project: KB assignee: me #Unresolved"},
		{"com query extra", []string{"mine", "-q", "Priority: Critical"}, "assignee: me #Unresolved Priority: Critical"},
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

func TestMine_LimitePadraoEFlag(t *testing.T) {
	var path, query, top string
	if _, err := executaContra(t, capturaRequest(issuesJSON, &path, &query, &top), "mine"); err != nil {
		t.Fatal(err)
	}
	if top != "20" {
		t.Errorf("$top padrão = %q, quero 20", top)
	}

	if _, err := executaContra(t, capturaRequest(issuesJSON, &path, &query, &top), "mine", "-n", "3"); err != nil {
		t.Fatal(err)
	}
	if top != "3" {
		t.Errorf("$top = %q, quero 3", top)
	}
}

func TestMine_UsaMesmaTabelaDoIssueList(t *testing.T) {
	out, err := executaContra(t, respondeJSON(issuesJSON), "mine")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}
	for _, quero := range []string{"BE-1", "Open", "Corrigir login"} {
		if !strings.Contains(out, quero) {
			t.Errorf("saída = %q, quero conter %q", out, quero)
		}
	}
}

func TestMine_Vazio_MensagemAmigavelESemErro(t *testing.T) {
	out, err := executaContra(t, respondeJSON(`[]`), "mine")
	if err != nil {
		t.Fatalf("erro = %v, quero nil", err)
	}
	if !strings.Contains(strings.ToLower(out), "nenhuma") {
		t.Errorf("saída = %q, quero mensagem de lista vazia", out)
	}
}

func TestMine_JSON(t *testing.T) {
	out, err := executaContra(t, respondeJSON(issuesJSON), "mine", "--json")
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
