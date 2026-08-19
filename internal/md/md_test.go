package md

import (
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	tests := []struct {
		nome   string
		titulo string
		quero  string
	}{
		{"simples", "Gestão de Pedidos", "gestao-de-pedidos"},
		{"com emoji", "[MÓDULO] Gestão de Pedidos", "modulo-gestao-de-pedidos"},
		{"data como titulo", "18/08/2026", "18-08-2026"},
		{"barras nao viram diretorio", "a/b/../c", "a-b-c"},
		{"espacos e simbolos", "  Como  gerar --- Pedido!  ", "como-gerar-pedido"},
		{"vazio", "   ", "sem-titulo"},
		{"so emoji", "🚀", "sem-titulo"},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			if got := Slug(tt.titulo); got != tt.quero {
				t.Errorf("Slug(%q) = %q, quero %q", tt.titulo, got, tt.quero)
			}
		})
	}
}

func TestSlug_LimitaTamanho(t *testing.T) {
	got := Slug(strings.Repeat("palavra ", 30))
	if len(got) > 60 {
		t.Errorf("len = %d, quero no máximo 60 (%q)", len(got), got)
	}
	if strings.HasSuffix(got, "-") {
		t.Errorf("slug não deve terminar em hífen: %q", got)
	}
}

func TestClean(t *testing.T) {
	tests := []struct {
		nome    string
		entrada string
		quero   string
	}{
		{
			"remove div de estilo mantendo o texto",
			`<div style="background: #f4dfe5; color: #b71540;">🎯 <b>OBJETIVO</b></div>`,
			"🎯 OBJETIVO",
		},
		{
			"decodifica entidades",
			"a &amp; b &lt;c&gt; &nbsp;d &quot;e&quot;",
			`a & b <c> d "e"`,
		},
		{
			"preserva markdown",
			"# Título\n\n**negrito** e `código`\n\n- item",
			"# Título\n\n**negrito** e `código`\n\n- item",
		},
		{
			"colapsa linhas em branco em excesso",
			"a\n\n\n\n\nb",
			"a\n\nb",
		},
		{
			"remove comentario html",
			"antes <!-- nota interna --> depois",
			"antes depois",
		},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			if got := Clean(tt.entrada); got != tt.quero {
				t.Errorf("Clean() = %q, quero %q", got, tt.quero)
			}
		})
	}
}
