package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const issueSyncJSON = `[{
	"idReadable":"BE-1","summary":"Corrigir login","description":"antes ![](image.png) depois",
	"created":1700000000000,"updated":1700000600000,
	"project":{"shortName":"BE"},
	"reporter":{"login":"henrique"},
	"customFields":[{"name":"State","value":{"name":"To Do"}}],
	"attachments":[
		{"name":"image.png","size":1000,"mimeType":"image/png","url":"/api/files/8-1?sign=abc"},
		{"name":"grande.png","size":15728640,"mimeType":"image/png","url":"/api/files/8-3?sign=ghi"},
		{"name":"video.mp4","size":13853793,"mimeType":"video/mp4","url":"/api/files/8-2?sign=def"}
	]
}]`

// servidorSync responde a lista de issues e o download de anexos.
func servidorSync(query *string, baixados *[]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/files/") {
			*baixados = append(*baixados, r.URL.Path)
			_, _ = w.Write([]byte("\x89PNG"))
			return
		}
		*query = r.URL.Query().Get("query")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(issueSyncJSON))
	}
}

func TestIssueSync_QueryPadraoEArquivosEscritos(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "issues")
	var query string
	var baixados []string

	out, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir)
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if query != "assignee: me" {
		t.Errorf("query = %q, quero \"assignee: me\"", query)
	}

	texto, err := os.ReadFile(filepath.Join(dir, "BE", "BE-1-corrigir-login.md"))
	if err != nil {
		t.Fatalf("issue não escrita: %v", err)
	}
	if !strings.Contains(string(texto), "state: To Do") {
		t.Errorf("frontmatter incompleto:\n%s", texto)
	}
	if _, err := os.Stat(filepath.Join(dir, "INDEX.md")); err != nil {
		t.Errorf("INDEX.md não gerado: %v", err)
	}
}

func TestIssueSync_BaixaImagemENaoBaixaVideo(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "issues")
	var query string
	var baixados []string

	if _, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir); err != nil {
		t.Fatal(err)
	}

	// Com o --max-size padrão (10 MB), a imagem de 15 MB também fica de fora.
	if len(baixados) != 1 || !strings.Contains(baixados[0], "8-1") {
		t.Errorf("downloads = %v, quero só a imagem pequena", baixados)
	}
	if _, err := os.Stat(filepath.Join(dir, "BE", "assets", "BE-1", "image.png")); err != nil {
		t.Errorf("imagem não salva: %v", err)
	}
}

func TestIssueSync_SemImagens(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "issues")
	var query string
	var baixados []string

	if _, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir, "--no-images"); err != nil {
		t.Fatal(err)
	}
	if len(baixados) != 0 {
		t.Errorf("downloads = %v, quero nenhum", baixados)
	}
}

func TestIssueSync_MaxSizePulaImagemAcimaDoLimite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "issues")
	var query string
	var baixados []string

	// O fixture tem uma imagem de 1 KB e outra de 15 MB.
	if _, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir, "--max-size", "10"); err != nil {
		t.Fatal(err)
	}
	if len(baixados) != 1 || !strings.Contains(baixados[0], "8-1") {
		t.Errorf("downloads = %v, quero só a imagem pequena", baixados)
	}

	// Diretório novo: no mesmo, o sync incremental (corretamente) pularia tudo.
	baixados = nil
	dir2 := filepath.Join(t.TempDir(), "issues2")
	if _, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir2, "--max-size", "20"); err != nil {
		t.Fatal(err)
	}
	if len(baixados) != 2 {
		t.Errorf("downloads = %v, quero as duas imagens com limite maior", baixados)
	}
}

func TestIssueSync_QueryCustomizada(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "issues")
	var query string
	var baixados []string

	if _, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir, "-p", "BE", "-q", "State: {In Progress}"); err != nil {
		t.Fatal(err)
	}
	if query != "project: BE assignee: me State: {In Progress}" {
		t.Errorf("query = %q", query)
	}
}

func TestIssueSync_JSON(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "issues")
	var query string
	var baixados []string

	out, err := executaContra(t, servidorSync(&query, &baixados), "issue", "sync", "--dir", dir, "--json")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	var resumo map[string]any
	if err := json.Unmarshal([]byte(out), &resumo); err != nil {
		t.Fatalf("saída não é JSON: %v (%q)", err, out)
	}
	if resumo["total"] != float64(1) {
		t.Errorf("resumo = %+v", resumo)
	}
}
