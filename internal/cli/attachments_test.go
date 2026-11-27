package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const issueAttachmentsJSON = `[
	{"name":"CONEMB-50.pdf","size":2048,"mimeType":"application/pdf","url":"/api/files/8-1?sign=abc"},
	{"name":"image7.png","size":512,"mimeType":"image/png","url":"/api/files/8-2?sign=def"}
]`

// servidorAnexos responde a lista de anexos e o conteúdo de cada download.
func servidorAnexos(path *string, baixados *[]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/files/") {
			*baixados = append(*baixados, r.URL.Path)
			_, _ = w.Write([]byte("conteudo de " + r.URL.Path))
			return
		}
		*path = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(issueAttachmentsJSON))
	}
}

func TestIssueAttachments_SemDir_ListaNomeTamanhoETipoSemBaixar(t *testing.T) {
	var path string
	var baixados []string
	out, err := executaContra(t, servidorAnexos(&path, &baixados), "issue", "attachments", "SMP-2517")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if path != "/api/issues/SMP-2517/attachments" {
		t.Errorf("path = %q, quero /api/issues/SMP-2517/attachments", path)
	}
	for _, quero := range []string{"CONEMB-50.pdf", "application/pdf", "image7.png"} {
		if !strings.Contains(out, quero) {
			t.Errorf("saída = %q, quero conter %q", out, quero)
		}
	}
	if len(baixados) != 0 {
		t.Errorf("baixados = %v, sem --dir não deveria baixar nada", baixados)
	}
}

func TestIssueAttachments_ComDir_BaixaTodosOsAnexosComONomeOriginal(t *testing.T) {
	var path string
	var baixados []string
	dir := filepath.Join(t.TempDir(), "anexos")
	out, err := executaContra(t, servidorAnexos(&path, &baixados), "issue", "attachments", "SMP-2517", "--dir", dir)
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	pdf, err := os.ReadFile(filepath.Join(dir, "CONEMB-50.pdf"))
	if err != nil {
		t.Fatalf("CONEMB-50.pdf não foi gravado: %v", err)
	}
	if string(pdf) != "conteudo de /api/files/8-1" {
		t.Errorf("conteúdo = %q", pdf)
	}
	if _, err := os.Stat(filepath.Join(dir, "image7.png")); err != nil {
		t.Errorf("image7.png não foi gravado: %v", err)
	}
}

func TestIssueAttachments_ComName_BaixaSoOsQueContemOTrecho(t *testing.T) {
	var path string
	var baixados []string
	dir := t.TempDir()
	out, err := executaContra(t, servidorAnexos(&path, &baixados), "issue", "attachments", "SMP-2517", "--dir", dir, "--name", "conemb")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if len(baixados) != 1 || baixados[0] != "/api/files/8-1" {
		t.Errorf("baixados = %v, quero só /api/files/8-1", baixados)
	}
	if _, err := os.Stat(filepath.Join(dir, "image7.png")); err == nil {
		t.Error("image7.png não deveria ser gravado com --name conemb")
	}
}

func TestIssueAttachments_NomeComCaminho_GravaSoONomeBase(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/files/") {
			_, _ = w.Write([]byte("x"))
			return
		}
		_, _ = w.Write([]byte(`[{"name":"../../fora.txt","size":1,"mimeType":"text/plain","url":"/api/files/8-9?sign=x"}]`))
	}
	dir := filepath.Join(t.TempDir(), "anexos")
	out, err := executaContra(t, handler, "issue", "attachments", "SMP-2517", "--dir", dir)
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if _, err := os.Stat(filepath.Join(dir, "fora.txt")); err != nil {
		t.Errorf("fora.txt deveria estar dentro de %s: %v", dir, err)
	}
}

func TestIssueAttachments_SemArgumento_Falha(t *testing.T) {
	var path string
	var baixados []string
	out, err := executaContra(t, servidorAnexos(&path, &baixados), "issue", "attachments")
	if err == nil {
		t.Fatalf("erro = nil, quero erro de argumento (saída: %s)", out)
	}
}
