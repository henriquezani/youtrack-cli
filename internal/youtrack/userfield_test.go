package youtrack

import (
	"strings"
	"testing"
)

var usuariosDoCampo = []User{
	{Login: "luiza.campanhol@siimp.com.br", FullName: "Luiza Campanhol", Email: "luiza.campanhol@siimp.com.br"},
	{Login: "nathalia.oliveira", FullName: "Nathalia Oliveira", Email: "nathalia.oliveira@siimp.com.br"},
	{Login: "bruna@siimp.com.br", FullName: "Bruna Letícia", Email: "bruna@siimp.com.br"},
	{Login: "bruna.duarte@siimp.com.br", FullName: "Bruna Duarte", Email: "bruna.duarte@siimp.com.br"},
	{Login: "bruna.cardoso@siimp.com.br", FullName: "Bruna Cardoso", Email: "bruna.cardoso@siimp.com.br", Banned: true},
}

func TestResolveUser_AchaOLogin(t *testing.T) {
	tests := []struct {
		nome  string
		termo string
		quero string
	}{
		{"login exato", "nathalia.oliveira", "nathalia.oliveira"},
		{"e-mail diferente do login", "Nathalia.Oliveira@siimp.com.br", "nathalia.oliveira"},
		{"nome completo", "luiza campanhol", "luiza.campanhol@siimp.com.br"},
		{"trecho único do nome", "Duarte", "bruna.duarte@siimp.com.br"},
		{"trecho sem acento", "leticia", "bruna@siimp.com.br"},
		{"espaços em volta", "  Luiza  ", "luiza.campanhol@siimp.com.br"},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got, err := ResolveUser(usuariosDoCampo, "Requestor", tt.termo)
			if err != nil {
				t.Fatalf("erro = %v", err)
			}
			if got != tt.quero {
				t.Errorf("ResolveUser(%q) = %q, quero %q", tt.termo, got, tt.quero)
			}
		})
	}
}

func TestResolveUser_Erros(t *testing.T) {
	tests := []struct {
		nome  string
		termo string
		citam []string
	}{
		{"ambíguo lista as opções", "bruna", []string{"Bruna Letícia", "bruna.duarte@siimp.com.br"}},
		{"inexistente lista os aceitos", "fulano", []string{"fulano", "Requestor", "Nathalia Oliveira"}},
		{"banido não é aceito", "bruna.cardoso@siimp.com.br", []string{"bruna.cardoso"}},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			_, err := ResolveUser(usuariosDoCampo, "Requestor", tt.termo)
			if err == nil {
				t.Fatal("erro = nil, quero erro")
			}
			for _, trecho := range tt.citam {
				if !strings.Contains(err.Error(), trecho) {
					t.Errorf("erro = %q, quero citando %q", err, trecho)
				}
			}
		})
	}
	_, err := ResolveUser(usuariosDoCampo, "Requestor", "bruna")
	if err != nil && strings.Contains(err.Error(), "Bruna Cardoso") {
		t.Errorf("erro = %q, não quero usuário banido entre as opções", err)
	}
}

func TestBuildFieldValue_UsuarioPorNomeViraLogin(t *testing.T) {
	campo := campoDoProjeto("UserProjectCustomField", "Requestor", false)
	campo.Bundle.Users = usuariosDoCampo

	got, err := BuildFieldValue(campo, []string{"Nathalia"})
	if err != nil {
		t.Fatalf("erro = %v", err)
	}
	if string(got.Value) != `{"login":"nathalia.oliveira"}` {
		t.Errorf("value = %s", got.Value)
	}
}
