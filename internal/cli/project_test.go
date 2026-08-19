package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// executaContra roda o CLI apontando para um servidor de teste, com config isolada.
func executaContra(t *testing.T, handler http.HandlerFunc, args ...string) (string, error) {
	t.Helper()

	t.Setenv("YOUTRACK_URL", "")
	t.Setenv("YOUTRACK_TOKEN", "")

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	completos := append(args,
		"--url", srv.URL,
		"--token", "perm:teste",
		"--config", filepath.Join(t.TempDir(), "config.json"),
	)

	var out bytes.Buffer
	root := NewRootCmd()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(completos)

	// Executa antes de ler o buffer: a ordem de avaliação dos valores de
	// retorno em Go não é garantida.
	err := root.Execute()
	return out.String(), err
}

func respondeJSON(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

const projetosJSON = `[
	{"id":"0-1","name":"Backend","shortName":"BE","archived":false},
	{"id":"0-2","name":"Legado","shortName":"LEG","archived":true}
]`

func TestProjectList_OmiteArquivadosPorPadrao(t *testing.T) {
	out, err := executaContra(t, respondeJSON(projetosJSON), "project", "list")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if !strings.Contains(out, "BE") || !strings.Contains(out, "Backend") {
		t.Errorf("saída = %q, quero o projeto ativo", out)
	}
	if strings.Contains(out, "LEG") {
		t.Errorf("saída = %q, não quero projeto arquivado sem --all", out)
	}
}

func TestProjectList_ComAll_IncluiArquivados(t *testing.T) {
	out, err := executaContra(t, respondeJSON(projetosJSON), "project", "list", "--all")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}
	if !strings.Contains(out, "LEG") {
		t.Errorf("saída = %q, quero o projeto arquivado", out)
	}
}

func TestProjectList_JSON(t *testing.T) {
	out, err := executaContra(t, respondeJSON(projetosJSON), "project", "list", "--json")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	var projetos []map[string]any
	if err := json.Unmarshal([]byte(out), &projetos); err != nil {
		t.Fatalf("saída não é JSON: %v (%q)", err, out)
	}
	if len(projetos) != 1 || projetos[0]["shortName"] != "BE" {
		t.Errorf("projetos = %+v", projetos)
	}
}

func TestProjectList_SemProjetos_MensagemAmigavelESemErro(t *testing.T) {
	out, err := executaContra(t, respondeJSON(`[]`), "project", "list")
	if err != nil {
		t.Fatalf("erro = %v, quero nil", err)
	}
	if !strings.Contains(strings.ToLower(out), "nenhum") {
		t.Errorf("saída = %q, quero mensagem de lista vazia", out)
	}
}
