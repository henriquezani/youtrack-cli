package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const camposWTFJSON = `[
	{"$type":"EnumProjectCustomField","field":{"name":"Type","fieldType":{"isMultiValue":false}},
	 "bundle":{"values":[{"name":"Análise"},{"name":"Bug"},{"name":"Ajuda"}]}},
	{"$type":"EnumProjectCustomField","field":{"name":"Client","fieldType":{"isMultiValue":false}},
	 "bundle":{"values":[{"name":"TRW"},{"name":"MAC"}]}},
	{"$type":"UserProjectCustomField","field":{"name":"Assignee","fieldType":{"isMultiValue":false}},
	 "bundle":{"aggregatedUsers":[
		{"login":"henrique.zani","fullName":"Henrique Zani","email":"henrique@siimp.com.br"},
		{"login":"maria","fullName":"Maria Silva","email":"maria@siimp.com.br"}]}},
	{"$type":"UserProjectCustomField","field":{"name":"Requestor","fieldType":{"isMultiValue":false}},
	 "bundle":{"aggregatedUsers":[
		{"login":"henrique.zani","fullName":"Henrique Zani","email":"henrique@siimp.com.br"},
		{"login":"luiza.campanhol@siimp.com.br","fullName":"Luiza Campanhol","email":"luiza.campanhol@siimp.com.br"}]}}
]`

// servidorCriacao é um fake do YouTrack para o fluxo de criação: responde projetos,
// campos e usuário, e guarda o corpo do POST /issues em *corpo (nil se não houve POST).
type servidorCriacao struct {
	corpo map[string]json.RawMessage
}

func (s *servidorCriacao) handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/api/admin/projects":
		_, _ = w.Write([]byte(`[{"id":"0-1","shortName":"SMP"},{"id":"0-444","shortName":"WTF","name":"N2"}]`))
	case r.URL.Path == "/api/admin/projects/0-444/customFields":
		_, _ = w.Write([]byte(camposWTFJSON))
	case r.URL.Path == "/api/users/me":
		_, _ = w.Write([]byte(`{"login":"henrique.zani","fullName":"Henrique Zani"}`))
	case r.Method == "POST" && r.URL.Path == "/api/issues":
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &s.corpo)
		_, _ = w.Write([]byte(`{"idReadable":"WTF-2100","summary":"Erro na fatura"}`))
	default:
		http.NotFound(w, r)
	}
}

// valorDoCampo devolve o JSON do value do campo customizado nome no corpo enviado.
func valorDoCampo(t *testing.T, corpo map[string]json.RawMessage, nome string) string {
	t.Helper()
	var campos []struct {
		Name  string          `json:"name"`
		Value json.RawMessage `json:"value"`
	}
	_ = json.Unmarshal(corpo["customFields"], &campos)
	for _, c := range campos {
		if c.Name == nome {
			return string(c.Value)
		}
	}
	return ""
}

func TestIssueCreate_PadroesWTFAnaliseEEu(t *testing.T) {
	s := &servidorCriacao{}
	out, err := executaContra(t, s.handler, "issue", "create", "-s", "Erro na fatura", "-f", "Client=trw")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if string(s.corpo["project"]) != `{"id":"0-444"}` {
		t.Errorf("project = %s, quero o WTF (0-444)", s.corpo["project"])
	}
	if string(s.corpo["summary"]) != `"Erro na fatura"` {
		t.Errorf("summary = %s", s.corpo["summary"])
	}
	checks := map[string]string{
		"Type":     `{"name":"Análise"}`,
		"Assignee": `{"login":"henrique.zani"}`,
		"Client":   `{"name":"TRW"}`,
	}
	for campo, quero := range checks {
		if got := valorDoCampo(t, s.corpo, campo); got != quero {
			t.Errorf("%s = %s, quero %s", campo, got, quero)
		}
	}
	if !strings.Contains(out, "WTF-2100") || !strings.Contains(out, "/issue/WTF-2100") {
		t.Errorf("saída = %q, quero o ID e o link da issue criada", out)
	}
}

func TestIssueCreate_FlagsSobrescrevemOsPadroes(t *testing.T) {
	s := &servidorCriacao{}
	_, err := executaContra(t, s.handler, "issue", "create", "-s", "x",
		"-t", "Bug", "-a", "maria", "-f", "Requestor=me", "-d", "passos")
	if err != nil {
		t.Fatalf("erro = %v", err)
	}
	if got := valorDoCampo(t, s.corpo, "Type"); got != `{"name":"Bug"}` {
		t.Errorf("Type = %s", got)
	}
	if got := valorDoCampo(t, s.corpo, "Assignee"); got != `{"login":"maria"}` {
		t.Errorf("Assignee = %s", got)
	}
	if got := valorDoCampo(t, s.corpo, "Requestor"); got != `{"login":"henrique.zani"}` {
		t.Errorf("Requestor = %s, quero me resolvido para o login", got)
	}
	if string(s.corpo["description"]) != `"passos"` {
		t.Errorf("description = %s", s.corpo["description"])
	}
}

func TestIssueCreate_TipoVazioNaoEnviaOCampo(t *testing.T) {
	s := &servidorCriacao{}
	if _, err := executaContra(t, s.handler, "issue", "create", "-s", "x", "-t", ""); err != nil {
		t.Fatalf("erro = %v", err)
	}
	if got := valorDoCampo(t, s.corpo, "Type"); got != "" {
		t.Errorf("Type = %s, quero o campo fora do corpo", got)
	}
}

func TestIssueCreate_DescricaoDeArquivo(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "card.md")
	if err := os.WriteFile(arquivo, []byte("# Card\n\ntexto"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &servidorCriacao{}
	if _, err := executaContra(t, s.handler, "issue", "create", "-s", "x", "--description-file", arquivo); err != nil {
		t.Fatalf("erro = %v", err)
	}
	if string(s.corpo["description"]) != `"# Card\n\ntexto"` {
		t.Errorf("description = %s", s.corpo["description"])
	}
}

func TestIssueCreate_DryRunImprimeCorpoSemPost(t *testing.T) {
	s := &servidorCriacao{}
	out, err := executaContra(t, s.handler, "issue", "create", "-s", "Erro na fatura", "--dry-run")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}
	if s.corpo != nil {
		t.Errorf("houve POST no --dry-run: %v", s.corpo)
	}
	if !strings.Contains(out, `"SingleEnumIssueCustomField"`) || !strings.Contains(out, `"Erro na fatura"`) {
		t.Errorf("saída = %q, quero o corpo JSON do POST", out)
	}
}

func TestIssueCreate_JSONImprimeIssueCriada(t *testing.T) {
	s := &servidorCriacao{}
	out, err := executaContra(t, s.handler, "issue", "create", "-s", "x", "--json")
	if err != nil {
		t.Fatalf("erro = %v", err)
	}
	if !strings.Contains(out, `"idReadable": "WTF-2100"`) {
		t.Errorf("saída = %q, quero o JSON da issue criada", out)
	}
}

func TestIssueCreate_Erros(t *testing.T) {
	tests := []struct {
		nome string
		args []string
		cita string
	}{
		{"sem summary", []string{}, "summary"},
		{"campo sem igual", []string{"-s", "x", "-f", "Client"}, "Client"},
		{"campo inexistente lista os do projeto", []string{"-s", "x", "-f", "Cliente=TRW"}, "Requestor"},
		{"valor fora do enum", []string{"-s", "x", "-t", "Analise"}, "Análise, Bug, Ajuda"},
		{"descrição dupla", []string{"-s", "x", "-d", "a", "--description-file", "b.md"}, "description"},
		{"projeto inexistente", []string{"-s", "x", "-p", "XYZ"}, "XYZ"},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			s := &servidorCriacao{}
			args := append([]string{"issue", "create"}, tt.args...)
			out, err := executaContra(t, s.handler, args...)
			if err == nil || !strings.Contains(err.Error(), tt.cita) {
				t.Errorf("erro = %v (saída %q), quero erro citando %q", err, out, tt.cita)
			}
			if s.corpo != nil {
				t.Errorf("houve POST apesar do erro: %v", s.corpo)
			}
		})
	}
}

func TestIssueCreate_UsuarioPorNomeOuEmail(t *testing.T) {
	s := &servidorCriacao{}
	_, err := executaContra(t, s.handler, "issue", "create", "-s", "x",
		"-a", "maria@siimp.com.br", "-f", "Requestor=Luiza")
	if err != nil {
		t.Fatalf("erro = %v", err)
	}
	if got := valorDoCampo(t, s.corpo, "Assignee"); got != `{"login":"maria"}` {
		t.Errorf("Assignee = %s, quero o login de maria@siimp.com.br", got)
	}
	if got := valorDoCampo(t, s.corpo, "Requestor"); got != `{"login":"luiza.campanhol@siimp.com.br"}` {
		t.Errorf("Requestor = %s, quero o login da Luiza", got)
	}
}

func TestIssueCreate_UsuarioForaDoCampo_FalhaSemPost(t *testing.T) {
	s := &servidorCriacao{}
	_, err := executaContra(t, s.handler, "issue", "create", "-s", "x", "-f", "Requestor=Maria")
	if err == nil || !strings.Contains(err.Error(), "Luiza Campanhol") {
		t.Errorf("erro = %v, quero erro listando quem o Requestor aceita", err)
	}
	if s.corpo != nil {
		t.Errorf("houve POST apesar do erro: %v", s.corpo)
	}
}
