package issues

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

func issue(id, titulo, projeto, descricao string, updated time.Time, anexos ...youtrack.Attachment) youtrack.Issue {
	var i youtrack.Issue
	i.IDReadable = id
	i.Summary = titulo
	i.Description = descricao
	i.Project.ShortName = projeto
	i.Updated = youtrack.Timestamp{Time: updated}
	i.Created = youtrack.Timestamp{Time: updated}
	i.Attachments = anexos
	i.CustomFields = []youtrack.CustomField{
		{Name: "State", Value: json.RawMessage(`{"name":"To Do"}`)},
		{Name: "Assignee", Value: json.RawMessage(`{"login":"maria","fullName":"Maria Silva"}`)},
	}
	return i
}

func png(nome string, tamanho int64) youtrack.Attachment {
	return youtrack.Attachment{Name: nome, Size: tamanho, MimeType: "image/png", URL: "/api/files/1?sign=x"}
}

func fonteDe(lista ...youtrack.Issue) Fonte {
	return func(fn func(youtrack.Issue) error) error {
		for _, i := range lista {
			if err := fn(i); err != nil {
				return err
			}
		}
		return nil
	}
}

func novaStore(t *testing.T) *Store {
	t.Helper()
	return &Store{
		Dir:     t.TempDir(),
		SiteURL: "https://acme.youtrack.cloud",
		Download: func(string) ([]byte, error) {
			return []byte("\x89PNG-bytes"), nil
		},
	}
}

func leArquivo(t *testing.T, partes ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(partes...))
	if err != nil {
		t.Fatalf("lendo %s: %v", filepath.Join(partes...), err)
	}
	return string(data)
}

func TestSync_EscreveIssueComFrontmatterEComentarios(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	i := issue("BE-1", "Corrigir login", "BE", "passos para reproduzir", quando)
	i.Comments = []youtrack.Comment{{
		ID: "1-1", Text: "estou olhando", Created: youtrack.Timestamp{Time: quando},
		Author: &youtrack.User{Login: "maria", FullName: "Maria Silva"},
	}}

	res, err := s.Sync(fonteDe(i))
	if err != nil {
		t.Fatalf("Sync() erro = %v", err)
	}
	if res.Escritos != 1 || res.Total != 1 {
		t.Errorf("Result = %+v", res)
	}

	texto := leArquivo(t, s.Dir, "BE", "BE-1-corrigir-login.md")
	for _, quero := range []string{
		"id: BE-1", "project: BE", "state: To Do", "assignee: Maria Silva",
		"https://acme.youtrack.cloud/issue/BE-1",
		"passos para reproduzir", "estou olhando", "Maria Silva",
	} {
		if !strings.Contains(texto, quero) {
			t.Errorf("arquivo não contém %q:\n%s", quero, texto)
		}
	}
}

func TestSync_BaixaImagemEReescreveCaminhoNoMarkdown(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	res, err := s.Sync(fonteDe(issue("BE-1", "T", "BE", "antes ![](image.png) depois", quando, png("image.png", 1000))))
	if err != nil {
		t.Fatalf("Sync() erro = %v", err)
	}
	if res.Anexos != 1 {
		t.Errorf("anexos baixados = %d, quero 1", res.Anexos)
	}

	if _, err := os.Stat(filepath.Join(s.Dir, "BE", "assets", "BE-1", "image.png")); err != nil {
		t.Errorf("imagem não foi salva: %v", err)
	}
	texto := leArquivo(t, s.Dir, "BE", "BE-1-t.md")
	if !strings.Contains(texto, "![](assets/BE-1/image.png)") {
		t.Errorf("caminho da imagem não foi reescrito:\n%s", texto)
	}
}

func TestSync_NaoBaixaVideoMasRegistraOLink(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)
	video := youtrack.Attachment{Name: "video.mp4", Size: 13 << 20, MimeType: "video/mp4", URL: "/api/files/2?sign=y"}

	res, err := s.Sync(fonteDe(issue("BE-1", "T", "BE", "corpo", quando, video)))
	if err != nil {
		t.Fatal(err)
	}
	if res.Anexos != 0 {
		t.Errorf("anexos = %d, quero 0 (vídeo não é baixado)", res.Anexos)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "BE", "assets", "BE-1", "video.mp4")); !os.IsNotExist(err) {
		t.Error("vídeo foi baixado")
	}

	texto := leArquivo(t, s.Dir, "BE", "BE-1-t.md")
	if !strings.Contains(texto, "video.mp4") || !strings.Contains(texto, "https://acme.youtrack.cloud/api/files/2?sign=y") {
		t.Errorf("quero o vídeo listado com link absoluto:\n%s", texto)
	}
}

func TestSync_RespeitaMaxSize(t *testing.T) {
	s := novaStore(t)
	s.MaxSize = 1000
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	res, err := s.Sync(fonteDe(issue("BE-1", "T", "BE", "corpo", quando, png("grande.png", 5000), png("pequena.png", 500))))
	if err != nil {
		t.Fatal(err)
	}
	if res.Anexos != 1 {
		t.Errorf("anexos = %d, quero 1 (a grande é pulada)", res.Anexos)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "BE", "assets", "BE-1", "grande.png")); !os.IsNotExist(err) {
		t.Error("imagem acima do limite foi baixada")
	}
}

func TestSync_SemDownload_EscreveIssueSemBaixarNada(t *testing.T) {
	s := novaStore(t)
	s.Download = nil
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	res, err := s.Sync(fonteDe(issue("BE-1", "T", "BE", "![](image.png)", quando, png("image.png", 100))))
	if err != nil {
		t.Fatalf("Sync() erro = %v", err)
	}
	if res.Escritos != 1 || res.Anexos != 0 {
		t.Errorf("Result = %+v", res)
	}
	if texto := leArquivo(t, s.Dir, "BE", "BE-1-t.md"); strings.Contains(texto, "assets/") {
		t.Errorf("sem download não deve reescrever caminho local:\n%s", texto)
	}
}

func TestSync_ErroNoDownload_NaoDerrubaOSync(t *testing.T) {
	s := novaStore(t)
	s.Download = func(string) ([]byte, error) { return nil, errors.New("500") }
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	res, err := s.Sync(fonteDe(issue("BE-1", "T", "BE", "corpo", quando, png("image.png", 100))))
	if err != nil {
		t.Fatalf("Sync() erro = %v, quero que o anexo falho não derrube o sync", err)
	}
	if res.Escritos != 1 {
		t.Errorf("Result = %+v, quero a issue escrita mesmo assim", res)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "BE", "BE-1-t.md")); err != nil {
		t.Errorf("issue não foi escrita: %v", err)
	}
}

func TestSync_NomeDeAnexoNaoEscapaDoDiretorio(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)
	malicioso := youtrack.Attachment{Name: "../../../etc/senha.png", Size: 10, MimeType: "image/png", URL: "/api/files/9"}

	if _, err := s.Sync(fonteDe(issue("BE-1", "T", "BE", "corpo", quando, malicioso))); err != nil {
		t.Fatal(err)
	}

	assets := filepath.Join(s.Dir, "BE", "assets", "BE-1")
	entradas, err := os.ReadDir(assets)
	if err != nil {
		t.Fatalf("lendo %s: %v", assets, err)
	}
	for _, e := range entradas {
		if strings.Contains(e.Name(), "..") || strings.Contains(e.Name(), string(os.PathSeparator)) {
			t.Errorf("nome de arquivo perigoso: %q", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "..", "..", "..", "etc", "senha.png")); err == nil {
		t.Fatal("arquivo escapou do diretório de destino")
	}
}

func TestSync_Incremental_NaoReescreveIssueInalterada(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)
	i := issue("BE-1", "T", "BE", "corpo", quando)

	if _, err := s.Sync(fonteDe(i)); err != nil {
		t.Fatal(err)
	}
	res, err := s.Sync(fonteDe(i))
	if err != nil {
		t.Fatal(err)
	}
	if res.Escritos != 0 || res.Ignorados != 1 {
		t.Errorf("Result = %+v, quero 0 escritos e 1 ignorado", res)
	}
}

func TestSync_GeraIndexComEstado(t *testing.T) {
	s := novaStore(t)
	quando := time.Date(2026, 8, 18, 15, 0, 0, 0, time.UTC)

	if _, err := s.Sync(fonteDe(
		issue("BE-1", "Corrigir login", "BE", "corpo", quando),
		issue("OPS-9", "Subir ambiente", "OPS", "corpo", quando),
	)); err != nil {
		t.Fatal(err)
	}

	texto := leArquivo(t, s.Dir, "INDEX.md")
	for _, quero := range []string{"BE", "OPS", "BE-1", "Corrigir login", "To Do", "BE-1-corrigir-login.md"} {
		if !strings.Contains(texto, quero) {
			t.Errorf("INDEX.md não contém %q:\n%s", quero, texto)
		}
	}
}
