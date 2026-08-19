package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestTable_AlinhaColunas(t *testing.T) {
	var buf bytes.Buffer

	err := Table(&buf, []string{"ID", "SUMMARY"}, [][]string{
		{"BE-1", "curto"},
		{"BE-100", "um resumo bem mais longo"},
	})
	if err != nil {
		t.Fatalf("Table() erro = %v", err)
	}

	linhas := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(linhas) != 3 {
		t.Fatalf("linhas = %d, quero 3 (cabeçalho + 2)", len(linhas))
	}
	if !strings.HasPrefix(linhas[0], "ID") {
		t.Errorf("cabeçalho = %q", linhas[0])
	}

	// A coluna SUMMARY precisa começar na mesma posição em todas as linhas.
	col := strings.Index(linhas[0], "SUMMARY")
	for _, l := range linhas[1:] {
		if strings.Index(l, strings.Fields(l)[1]) != col {
			t.Errorf("coluna desalinhada em %q (esperado offset %d)", l, col)
		}
	}
}

func TestTable_SemLinhas_ImprimeSoCabecalho(t *testing.T) {
	var buf bytes.Buffer

	if err := Table(&buf, []string{"ID", "NAME"}, nil); err != nil {
		t.Fatalf("Table() erro = %v", err)
	}
	if linhas := strings.Count(buf.String(), "\n"); linhas != 1 {
		t.Errorf("linhas = %d, quero 1", linhas)
	}
}

func TestJSON_SaidaIndentadaEValida(t *testing.T) {
	var buf bytes.Buffer

	if err := JSON(&buf, map[string]string{"id": "BE-1"}); err != nil {
		t.Fatalf("JSON() erro = %v", err)
	}
	if !json.Valid(buf.Bytes()) {
		t.Fatalf("saída não é JSON válido: %q", buf.String())
	}
	if !strings.Contains(buf.String(), "\n") {
		t.Error("quero saída indentada com quebra de linha")
	}
}

func TestJSON_ListaVazia_SaiComoArrayVazio(t *testing.T) {
	var buf bytes.Buffer

	var vazio []string
	if err := JSON(&buf, vazio); err != nil {
		t.Fatalf("JSON() erro = %v", err)
	}
	if got := strings.TrimSpace(buf.String()); got != "[]" {
		t.Errorf("JSON() = %q, quero [] (nunca null)", got)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		nome  string
		texto string
		max   int
		quero string
	}{
		{"cabe", "curto", 10, "curto"},
		{"exato", "12345", 5, "12345"},
		{"corta", "1234567890", 5, "1234…"},
		{"conta runas, nao bytes", "áéíóúàâ", 4, "áéí…"},
		{"quebra de linha vira espaco", "linha1\nlinha2", 20, "linha1 linha2"},
		{"max invalido devolve original", "abc", 0, "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			if got := Truncate(tt.texto, tt.max); got != tt.quero {
				t.Errorf("Truncate(%q, %d) = %q, quero %q", tt.texto, tt.max, got, tt.quero)
			}
		})
	}
}
