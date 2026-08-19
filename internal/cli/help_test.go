package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type pflagFlag = pflag.Flag

// caminhos devolve o caminho completo de cada comando disponível da árvore.
func caminhos(cmd *cobra.Command, prefixo string) []string {
	var todos []string

	for _, filho := range cmd.Commands() {
		if !filho.IsAvailableCommand() || filho.Name() == "help" || filho.Name() == "completion" {
			continue
		}
		caminho := strings.TrimSpace(prefixo + " " + filho.Name())
		todos = append(todos, caminho)
		todos = append(todos, caminhos(filho, caminho)...)
	}
	return todos
}

// Guarda: qualquer comando novo precisa aparecer em `youtrack help`.
func TestHelp_ListaTodosOsComandosDaArvore(t *testing.T) {
	out, err := executa(t, "help")
	if err != nil {
		t.Fatalf("help erro = %v", err)
	}

	for _, caminho := range caminhos(NewRootCmd(), "") {
		if !strings.Contains(out, caminho) {
			t.Errorf("`youtrack help` não menciona o comando %q:\n%s", caminho, out)
		}
	}
}

// Guarda: qualquer flag nova precisa aparecer em `youtrack help`.
func TestHelp_ListaTodasAsFlags(t *testing.T) {
	out, err := executa(t, "help")
	if err != nil {
		t.Fatalf("help erro = %v", err)
	}

	root := NewRootCmd()
	var faltando []string

	var percorre func(cmd *cobra.Command)
	percorre = func(cmd *cobra.Command) {
		cmd.LocalFlags().VisitAll(func(f *pflagFlag) {
			if f.Hidden {
				return
			}
			if !strings.Contains(out, "--"+f.Name) {
				faltando = append(faltando, cmd.Name()+" --"+f.Name)
			}
		})
		for _, filho := range cmd.Commands() {
			if filho.IsAvailableCommand() {
				percorre(filho)
			}
		}
	}
	percorre(root)

	if len(faltando) > 0 {
		t.Errorf("flags ausentes no help: %v\n%s", faltando, out)
	}
}

func TestHelp_MostraComandosPrincipaisEDescricoes(t *testing.T) {
	out, err := executa(t, "help")
	if err != nil {
		t.Fatalf("help erro = %v", err)
	}

	for _, quero := range []string{
		"auth login", "auth status", "auth logout",
		"project list",
		"issue list", "issue view", "mine",
		"kb search", "kb view", "kb sync",
		"--json", "--config", "--url", "--token",
		"-p", "-n", "--all", "--dir",
	} {
		if !strings.Contains(out, quero) {
			t.Errorf("help não contém %q:\n%s", quero, out)
		}
	}
}

func TestHelp_ComArgumento_MostraAjudaDoComando(t *testing.T) {
	out, err := executa(t, "help", "issue", "view")
	if err != nil {
		t.Fatalf("help erro = %v", err)
	}

	if !strings.Contains(out, "issue view") {
		t.Errorf("quero a ajuda de `issue view`:\n%s", out)
	}
	if strings.Contains(out, "kb sync") {
		t.Errorf("ajuda de um comando não deve despejar a árvore inteira:\n%s", out)
	}
}

func TestHelp_ComandoInexistente_Falha(t *testing.T) {
	if _, err := executa(t, "help", "naoexiste"); err == nil {
		t.Fatal("erro = nil, quero erro para comando desconhecido")
	}
}
