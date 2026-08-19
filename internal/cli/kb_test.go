package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const artigosJSON = `[
	{"idReadable":"KB-A-152","summary":"[MÓDULO] Gestão de Pedidos",
	 "project":{"shortName":"KB"},"updated":1787056973347},
	{"idReadable":"DOC-A-521","summary":"Gestão de Pedidos",
	 "project":{"shortName":"DOC"},"updated":1787056973347}
]`

const artigoUnicoJSON = `{
	"idReadable":"KB-A-152","summary":"[MÓDULO] Gestão de Pedidos",
	"project":{"shortName":"KB"},"parentArticle":{"idReadable":"KB-A-1150"},
	"updated":1787056973347,
	"content":"<div style=\"background: #f4dfe5;\">🎯 <b>OBJETIVO</b></div>\n\nDescrição do módulo."
}`

func TestKBSearch_MontaQuery(t *testing.T) {
	tests := []struct {
		nome  string
		args  []string
		quero string
	}{
		{"termo simples", []string{"kb", "search", "carga"}, "carga"},
		{"varias palavras", []string{"kb", "search", "programação", "de", "carga"}, "programação de carga"},
		{"filtrando projeto", []string{"kb", "search", "carga", "-p", "DOC"}, "project: DOC carga"},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			var path, query, top string
			out, err := executaContra(t, capturaRequest(artigosJSON, &path, &query, &top), tt.args...)
			if err != nil {
				t.Fatalf("erro = %v (saída: %s)", err, out)
			}
			if path != "/api/articles" {
				t.Errorf("path = %q, quero /api/articles", path)
			}
			if query != tt.quero {
				t.Errorf("query = %q, quero %q", query, tt.quero)
			}
		})
	}
}

func TestKBSearch_SemTermo_Falha(t *testing.T) {
	out, err := executaContra(t, respondeJSON(artigosJSON), "kb", "search")
	if err == nil {
		t.Fatalf("erro = nil, quero exigir um termo de busca (saída: %s)", out)
	}
}

func TestKBSearch_MostraIDProjetoETitulo(t *testing.T) {
	out, err := executaContra(t, respondeJSON(artigosJSON), "kb", "search", "carga")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}
	for _, quero := range []string{"KB-A-152", "KB", "Gestão de Pedidos", "DOC-A-521"} {
		if !strings.Contains(out, quero) {
			t.Errorf("saída = %q, quero conter %q", out, quero)
		}
	}
}

func TestKBSearch_Vazio_MensagemAmigavelESemErro(t *testing.T) {
	out, err := executaContra(t, respondeJSON(`[]`), "kb", "search", "inexistente")
	if err != nil {
		t.Fatalf("erro = %v, quero nil", err)
	}
	if !strings.Contains(strings.ToLower(out), "nenhum") {
		t.Errorf("saída = %q, quero mensagem de lista vazia", out)
	}
}

func TestKBView_ImprimeMarkdownLimpoComFrontmatter(t *testing.T) {
	var path, query, top string
	out, err := executaContra(t, capturaRequest(artigoUnicoJSON, &path, &query, &top), "kb", "view", "KB-A-152")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	if path != "/api/articles/KB-A-152" {
		t.Errorf("path = %q", path)
	}
	if !strings.HasPrefix(out, "---\n") {
		t.Errorf("quero frontmatter no início:\n%s", out)
	}
	for _, quero := range []string{"id: KB-A-152", "url: ", "OBJETIVO", "Descrição do módulo."} {
		if !strings.Contains(out, quero) {
			t.Errorf("saída não contém %q:\n%s", quero, out)
		}
	}
	if strings.Contains(out, "background:") {
		t.Errorf("HTML de estilo vazou para a saída:\n%s", out)
	}
}

func TestKBView_SemArgumento_Falha(t *testing.T) {
	if _, err := executaContra(t, respondeJSON(artigoUnicoJSON), "kb", "view"); err == nil {
		t.Fatal("erro = nil, quero erro de argumento")
	}
}

func TestKBView_JSON(t *testing.T) {
	out, err := executaContra(t, respondeJSON(artigoUnicoJSON), "kb", "view", "KB-A-152", "--json")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}
	var artigo map[string]any
	if err := json.Unmarshal([]byte(out), &artigo); err != nil {
		t.Fatalf("saída não é JSON: %v (%q)", err, out)
	}
	if artigo["idReadable"] != "KB-A-152" {
		t.Errorf("artigo = %+v", artigo)
	}
}

func TestKBSync_EscreveArquivosEIndex(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "kb")

	// A paginação para quando a página volta incompleta: uma resposta basta.
	out, err := executaContra(t, respondeJSON("["+artigoUnicoJSON+"]"), "kb", "sync", "--dir", dir)
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}

	arquivo := filepath.Join(dir, "KB", "KB-A-152-modulo-gestao-de-pedidos.md")
	data, err := os.ReadFile(arquivo)
	if err != nil {
		t.Fatalf("artigo não foi escrito em %s: %v", arquivo, err)
	}
	if !strings.Contains(string(data), "Descrição do módulo.") {
		t.Errorf("conteúdo inesperado:\n%s", data)
	}
	if _, err := os.Stat(filepath.Join(dir, "INDEX.md")); err != nil {
		t.Errorf("INDEX.md não gerado: %v", err)
	}
	if !strings.Contains(out, "1") {
		t.Errorf("saída = %q, quero um resumo com a contagem", out)
	}
}
