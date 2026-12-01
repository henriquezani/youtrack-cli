package youtrack

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestProjectByShortName_AchaSemDiferenciarCaixa(t *testing.T) {
	var gotRawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`[
			{"id":"0-1","name":"Siimp","shortName":"SMP"},
			{"id":"0-444","name":"N2","shortName":"WTF"}
		]`))
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "perm:token")

	p, err := c.ProjectByShortName(context.Background(), "wtf")
	if err != nil {
		t.Fatalf("ProjectByShortName() erro = %v", err)
	}
	if p.ID != "0-444" {
		t.Errorf("ID = %q, quero 0-444", p.ID)
	}
	// Sem $top o YouTrack corta a lista em 42 projetos.
	if !strings.Contains(gotRawQuery, "$top=") {
		t.Errorf("query = %q, quero um $top explícito", gotRawQuery)
	}
}

func TestProjectByShortName_Inexistente_ErroComOValor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"0-1","name":"Siimp","shortName":"SMP"}]`))
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "perm:token")

	_, err := c.ProjectByShortName(context.Background(), "XYZ")
	if err == nil || !strings.Contains(err.Error(), "XYZ") {
		t.Errorf("erro = %v, quero erro citando XYZ", err)
	}
}

func TestProjectFields_EnviaPathEFieldsEFazParse(t *testing.T) {
	fixture, err := os.ReadFile("testdata/project_custom_fields.json")
	if err != nil {
		t.Fatal(err)
	}
	var gotPath, gotFields string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotFields = r.URL.Query().Get("fields")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "perm:token")

	campos, err := c.ProjectFields(context.Background(), "0-444")
	if err != nil {
		t.Fatalf("ProjectFields() erro = %v", err)
	}
	if gotPath != "/api/admin/projects/0-444/customFields" {
		t.Errorf("path = %q", gotPath)
	}
	for _, f := range []string{"$type", "isMultiValue", "values(name)", "aggregatedUsers(login,fullName,email,banned)", "canBeEmpty", "defaultValues(name)"} {
		if !strings.Contains(gotFields, f) {
			t.Errorf("fields = %q, quero conter %s", gotFields, f)
		}
	}
	tipo := campos[0]
	if tipo.Kind != "EnumProjectCustomField" || tipo.Field.Name != "Type" {
		t.Errorf("campos[0] = %+v", tipo)
	}
	if len(tipo.Bundle.Values) == 0 || tipo.Bundle.Values[0].Name != "Análise" {
		t.Errorf("bundle de Type = %+v, quero começar por Análise", tipo.Bundle.Values)
	}
}

func TestCreateIssue_FazPostComCorpoEDevolveID(t *testing.T) {
	var gotMethod, gotPath, gotFields, gotContentType string
	var gotBody map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		gotFields = r.URL.Query().Get("fields")
		gotContentType = r.Header.Get("Content-Type")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"idReadable":"WTF-2100","summary":"Erro na fatura","$type":"Issue"}`))
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "perm:token")

	nova := NewIssue{
		Project:     ProjectRef{ID: "0-444"},
		Summary:     "Erro na fatura",
		Description: "passos",
		CustomFields: []IssueFieldValue{
			{Kind: "SingleEnumIssueCustomField", Name: "Type", Value: json.RawMessage(`{"name":"Análise"}`)},
		},
	}
	issue, err := c.CreateIssue(context.Background(), nova)
	if err != nil {
		t.Fatalf("CreateIssue() erro = %v", err)
	}

	if gotMethod != "POST" || gotPath != "/api/issues" {
		t.Errorf("request = %s %s, quero POST /api/issues", gotMethod, gotPath)
	}
	if !strings.Contains(gotFields, "idReadable") {
		t.Errorf("fields = %q, quero conter idReadable", gotFields)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q", gotContentType)
	}
	if string(gotBody["project"]) != `{"id":"0-444"}` {
		t.Errorf("project = %s", gotBody["project"])
	}
	if !strings.Contains(string(gotBody["customFields"]), `"$type":"SingleEnumIssueCustomField"`) {
		t.Errorf("customFields = %s", gotBody["customFields"])
	}
	if issue.IDReadable != "WTF-2100" {
		t.Errorf("IDReadable = %q, quero WTF-2100", issue.IDReadable)
	}
}

func campoDoProjeto(kind, nome string, multi bool, valores ...string) ProjectField {
	pf := ProjectField{Kind: kind}
	pf.Field.Name = nome
	pf.Field.FieldType.IsMultiValue = multi
	for _, v := range valores {
		pf.Bundle.Values = append(pf.Bundle.Values, BundleValue{Name: v})
	}
	return pf
}

func TestBuildFieldValue_MapeiaTipoDoProjetoParaTipoDaIssue(t *testing.T) {
	tests := []struct {
		nome      string
		campo     ProjectField
		valores   []string
		queroTipo string
		queroVal  string
	}{
		{"enum simples normaliza a caixa", campoDoProjeto("EnumProjectCustomField", "Type", false, "Análise", "Bug"),
			[]string{"análise"}, "SingleEnumIssueCustomField", `{"name":"Análise"}`},
		{"enum múltiplo", campoDoProjeto("EnumProjectCustomField", "Tags", true, "A", "B"),
			[]string{"A", "B"}, "MultiEnumIssueCustomField", `[{"name":"A"},{"name":"B"}]`},
		{"estado", campoDoProjeto("StateProjectCustomField", "State", false, "To Do", "Done"),
			[]string{"to do"}, "StateIssueCustomField", `{"name":"To Do"}`},
		{"usuário vai por login", campoDoProjeto("UserProjectCustomField", "Assignee", false),
			[]string{"maria"}, "SingleUserIssueCustomField", `{"login":"maria"}`},
		{"período vai por presentation", campoDoProjeto("PeriodProjectCustomField", "Estimation", false),
			[]string{"2h"}, "PeriodIssueCustomField", `{"presentation":"2h"}`},
		{"simples vai como texto", campoDoProjeto("SimpleProjectCustomField", "Liive ID", false),
			[]string{"123"}, "SimpleIssueCustomField", `"123"`},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got, err := BuildFieldValue(tt.campo, tt.valores)
			if err != nil {
				t.Fatalf("erro = %v", err)
			}
			if got.Kind != tt.queroTipo || got.Name != tt.campo.Field.Name || string(got.Value) != tt.queroVal {
				t.Errorf("got = {%s %s %s}, quero {%s %s %s}",
					got.Kind, got.Name, got.Value, tt.queroTipo, tt.campo.Field.Name, tt.queroVal)
			}
		})
	}
}

func TestBuildFieldValue_Erros(t *testing.T) {
	tests := []struct {
		nome    string
		campo   ProjectField
		valores []string
		cita    string
	}{
		{"valor fora do bundle lista os válidos", campoDoProjeto("EnumProjectCustomField", "Type", false, "Análise", "Bug"),
			[]string{"Analise"}, "Análise, Bug"},
		{"dois valores em campo simples", campoDoProjeto("EnumProjectCustomField", "Type", false, "Análise", "Bug"),
			[]string{"Análise", "Bug"}, "Type"},
		{"tipo de campo não suportado", campoDoProjeto("TextProjectCustomField", "Notas", false),
			[]string{"x"}, "TextProjectCustomField"},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			_, err := BuildFieldValue(tt.campo, tt.valores)
			if err == nil || !strings.Contains(err.Error(), tt.cita) {
				t.Errorf("erro = %v, quero erro citando %q", err, tt.cita)
			}
		})
	}
}
