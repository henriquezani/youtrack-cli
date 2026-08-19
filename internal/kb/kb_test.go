package kb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

func artigo(id, titulo, projeto, pai, conteudo string, updated time.Time) youtrack.Article {
	var a youtrack.Article
	a.IDReadable = id
	a.Summary = titulo
	a.Content = conteudo
	a.Project.ShortName = projeto
	a.ParentArticle.IDReadable = pai
	a.Updated = youtrack.Timestamp{Time: updated}
	return a
}

func fonteDe(artigos ...youtrack.Article) Fonte {
	return func(fn func(youtrack.Article) error) error {
		for _, a := range artigos {
			if err := fn(a); err != nil {
				return err
			}
		}
		return nil
	}
}

func novaStore(t *testing.T) *Store {
	t.Helper()
	return &Store{Dir: t.TempDir(), SiteURL: "https://acme.youtrack.cloud"}
}

func TestSync_EscreveArquivoComFrontmatter(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 32, 2, 0, time.UTC)

	res, err := s.Sync(fonteDe(artigo("KB-A-152", "[MÓDULO] Gestão de Pedidos", "KB", "KB-A-1150", "# Introdução\n\nconteúdo", quando)))
	if err != nil {
		t.Fatalf("Sync() erro = %v", err)
	}
	if res.Escritos != 1 || res.Total != 1 {
		t.Errorf("Result = %+v, quero 1 escrito", res)
	}

	caminho := filepath.Join(s.Dir, "KB", "KB-A-152-modulo-gestao-de-pedidos.md")
	data, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("arquivo esperado em %s: %v", caminho, err)
	}

	texto := string(data)
	for _, quero := range []string{
		"id: KB-A-152",
		"project: KB",
		"parent: KB-A-1150",
		"https://acme.youtrack.cloud/articles/KB-A-152",
		"# Introdução",
	} {
		if !strings.Contains(texto, quero) {
			t.Errorf("arquivo não contém %q:\n%s", quero, texto)
		}
	}
	if !strings.HasPrefix(texto, "---\n") {
		t.Error("arquivo deve começar com frontmatter")
	}
}

func TestSync_Incremental_NaoReescreveArtigoInalterado(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)
	a := artigo("KB-A-1", "Título", "KB", "", "corpo", quando)

	if _, err := s.Sync(fonteDe(a)); err != nil {
		t.Fatal(err)
	}

	res, err := s.Sync(fonteDe(a))
	if err != nil {
		t.Fatal(err)
	}
	if res.Escritos != 0 || res.Ignorados != 1 {
		t.Errorf("Result = %+v, quero 0 escritos e 1 ignorado", res)
	}
}

func TestSync_ArtigoAtualizado_Reescreve(t *testing.T) {
	s := novaStore(t)
	base := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	if _, err := s.Sync(fonteDe(artigo("KB-A-1", "Título", "KB", "", "antigo", base))); err != nil {
		t.Fatal(err)
	}

	res, err := s.Sync(fonteDe(artigo("KB-A-1", "Título", "KB", "", "novo", base.Add(time.Hour))))
	if err != nil {
		t.Fatal(err)
	}
	if res.Escritos != 1 {
		t.Errorf("Result = %+v, quero 1 reescrito", res)
	}

	data, err := os.ReadFile(filepath.Join(s.Dir, "KB", "KB-A-1-titulo.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "novo") {
		t.Error("conteúdo não foi atualizado")
	}
}

func TestSync_TituloRenomeado_RemoveArquivoAntigo(t *testing.T) {
	s := novaStore(t)
	base := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	if _, err := s.Sync(fonteDe(artigo("KB-A-1", "Nome Antigo", "KB", "", "corpo", base))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Sync(fonteDe(artigo("KB-A-1", "Nome Novo", "KB", "", "corpo", base.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(s.Dir, "KB", "KB-A-1-nome-antigo.md")); !os.IsNotExist(err) {
		t.Error("arquivo com o nome antigo continua no disco")
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "KB", "KB-A-1-nome-novo.md")); err != nil {
		t.Errorf("arquivo com o nome novo não existe: %v", err)
	}
}

func TestSync_GeraIndexComHierarquia(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	_, err := s.Sync(fonteDe(
		artigo("KB-A-1", "Módulos", "KB", "", "raiz", quando),
		artigo("KB-A-2", "Gestão de Pedidos", "KB", "KB-A-1", "filho", quando),
		artigo("DOC-A-9", "Como criar um pedido", "DOC", "", "outro projeto", quando),
	))
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(s.Dir, "INDEX.md"))
	if err != nil {
		t.Fatalf("INDEX.md não gerado: %v", err)
	}
	texto := string(data)

	for _, quero := range []string{"KB", "DOC", "KB-A-1", "KB-A-2", "Gestão de Pedidos", "KB-A-2-gestao-de-pedidos.md"} {
		if !strings.Contains(texto, quero) {
			t.Errorf("INDEX.md não contém %q:\n%s", quero, texto)
		}
	}

	linhas := strings.Split(texto, "\n")
	var iPai, iFilho int
	for i, l := range linhas {
		if strings.Contains(l, "KB-A-1") && !strings.Contains(l, "KB-A-2") {
			iPai = i
		}
		if strings.Contains(l, "KB-A-2") {
			iFilho = i
		}
	}
	if iFilho <= iPai {
		t.Error("o filho deve aparecer depois do pai na árvore")
	}
	if !strings.HasPrefix(linhas[iFilho], "  ") && !strings.HasPrefix(linhas[iFilho], "\t") {
		t.Errorf("linha do filho deve ser indentada: %q", linhas[iFilho])
	}
}

func TestSync_ConteudoComHTML_ELimpoNoDisco(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)
	html := `<div style="background: #f4dfe5;">🎯 <b>OBJETIVO</b></div>` + "\n\ntexto"

	if _, err := s.Sync(fonteDe(artigo("KB-A-1", "T", "KB", "", html, quando))); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(s.Dir, "KB", "KB-A-1-t.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "background:") {
		t.Errorf("HTML de estilo foi para o disco:\n%s", data)
	}
}

func TestDefaultDir_RespeitaXDGDataHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	got, err := DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir() erro = %v", err)
	}
	want := filepath.Join(dir, "youtrack-cli", "kb")
	if got != want {
		t.Errorf("DefaultDir() = %q, quero %q", got, want)
	}
}
