// Package issues materializa as issues do YouTrack em arquivos markdown locais.
package issues

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/henriquezani/youtrack-cli/internal/md"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

const nomeIndice = ".index.json"

// Fonte entrega issues ao Sync — normalmente Client.EachIssue.
type Fonte func(func(youtrack.Issue) error) error

// Store é o diretório local onde as issues são materializadas.
type Store struct {
	Dir     string
	SiteURL string
	// Download baixa um anexo pela URL relativa. Nil desliga o download.
	Download func(caminho string) ([]byte, error)
	// MaxSize é o tamanho máximo de anexo baixado, em bytes (0 = sem limite).
	MaxSize int64
}

// Result resume o que o Sync fez.
type Result struct {
	Total     int
	Escritos  int
	Ignorados int
	Anexos    int
}

type entrada struct {
	Updated time.Time `json:"updated"`
	Path    string    `json:"path"`
	Title   string    `json:"title"`
	Project string    `json:"project"`
	State   string    `json:"state,omitempty"`
}

type indice map[string]entrada

// Sync escreve/atualiza as issues no disco, baixa as imagens anexadas e
// regenera o INDEX.md. Issues cujo `updated` não mudou são ignoradas.
func (s *Store) Sync(fonte Fonte) (Result, error) {
	var res Result

	anterior, err := s.carregaIndice()
	if err != nil {
		return res, err
	}
	atual := make(indice, len(anterior))

	err = fonte(func(i youtrack.Issue) error {
		res.Total++

		destino := s.caminhoRelativo(i)
		nova := entrada{
			Updated: i.Updated.Time,
			Path:    destino,
			Title:   i.Summary,
			Project: i.Project.ShortName,
			State:   i.Field("State"),
		}
		atual[i.IDReadable] = nova

		antiga, existia := anterior[i.IDReadable]
		if existia && antiga.Path == destino && antiga.Updated.Equal(nova.Updated) {
			if _, err := os.Stat(filepath.Join(s.Dir, destino)); err == nil {
				res.Ignorados++
				return nil
			}
		}

		locais, baixados := s.baixaAnexos(i)
		res.Anexos += baixados

		if err := s.escreveIssue(destino, i, locais); err != nil {
			return err
		}
		if existia && antiga.Path != destino {
			_ = os.Remove(filepath.Join(s.Dir, antiga.Path))
		}

		res.Escritos++
		return nil
	})
	if err != nil {
		return res, err
	}

	if err := s.escreveIndex(atual); err != nil {
		return res, err
	}
	return res, s.salvaIndice(atual)
}

// baixaAnexos grava as imagens da issue em <PROJ>/assets/<ID>/ e devolve o mapa
// nome-do-anexo → caminho relativo ao arquivo markdown.
func (s *Store) baixaAnexos(i youtrack.Issue) (map[string]string, int) {
	locais := map[string]string{}
	if s.Download == nil {
		return locais, 0
	}

	todos := append([]youtrack.Attachment{}, i.Attachments...)
	for _, c := range i.Comments {
		todos = append(todos, c.Attachments...)
	}

	var baixados int
	for _, a := range todos {
		if !a.IsImage() || a.URL == "" {
			continue
		}
		if s.MaxSize > 0 && a.Size > s.MaxSize {
			continue
		}

		nome := nomeSeguro(a.Name)
		if nome == "" {
			continue
		}

		data, err := s.Download(a.URL)
		if err != nil {
			// Um anexo que falha não invalida a issue inteira.
			continue
		}

		rel := filepath.Join("assets", i.IDReadable, nome)
		completo := filepath.Join(s.Dir, filepath.Dir(s.caminhoRelativo(i)), rel)
		if err := os.MkdirAll(filepath.Dir(completo), 0o755); err != nil {
			continue
		}
		if err := os.WriteFile(completo, data, 0o644); err != nil {
			continue
		}

		locais[a.Name] = filepath.ToSlash(rel)
		baixados++
	}
	return locais, baixados
}

// nomeSeguro impede que o nome do anexo escape do diretório de destino.
func nomeSeguro(nome string) string {
	nome = filepath.Base(filepath.Clean("/" + strings.ReplaceAll(nome, "\\", "/")))
	if nome == "." || nome == string(filepath.Separator) || nome == ".." {
		return ""
	}
	return nome
}

func (s *Store) caminhoRelativo(i youtrack.Issue) string {
	projeto := strings.ToUpper(md.Slug(i.Project.ShortName))
	if projeto == strings.ToUpper("sem-titulo") {
		projeto = "OUTROS"
	}
	return filepath.Join(projeto, i.IDReadable+"-"+md.Slug(i.Summary)+".md")
}

func (s *Store) escreveIssue(destino string, i youtrack.Issue, locais map[string]string) error {
	completo := filepath.Join(s.Dir, destino)
	if err := os.MkdirAll(filepath.Dir(completo), 0o755); err != nil {
		return fmt.Errorf("criando diretório: %w", err)
	}

	site := strings.TrimSuffix(s.SiteURL, "/")

	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", i.IDReadable)
	fmt.Fprintf(&b, "title: %s\n", yamlString(i.Summary))
	fmt.Fprintf(&b, "project: %s\n", i.Project.ShortName)
	for _, campo := range []string{"State", "Type", "Priority", "Assignee"} {
		if valor := i.Field(campo); valor != "" {
			fmt.Fprintf(&b, "%s: %s\n", strings.ToLower(campo), yamlString(valor))
		}
	}
	if i.Reporter != nil {
		fmt.Fprintf(&b, "reporter: %s\n", yamlString(nomeUsuario(i.Reporter)))
	}
	if !i.Created.IsZero() {
		fmt.Fprintf(&b, "created: %s\n", i.Created.Format(time.RFC3339))
	}
	if !i.Updated.IsZero() {
		fmt.Fprintf(&b, "updated: %s\n", i.Updated.Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "url: %s/issue/%s\n", site, i.IDReadable)
	b.WriteString("---\n\n")

	fmt.Fprintf(&b, "# %s\n\n", i.Summary)
	if desc := md.Clean(i.Description); desc != "" {
		b.WriteString(reescreveImagens(desc, locais))
		b.WriteString("\n")
	}

	if lista := anexosNaoBaixados(i, locais, site); len(lista) > 0 {
		b.WriteString("\n## Anexos\n\n")
		for _, linha := range lista {
			fmt.Fprintf(&b, "- %s\n", linha)
		}
	}

	if len(i.Comments) > 0 {
		b.WriteString("\n## Comentários\n")
		for _, c := range i.Comments {
			fmt.Fprintf(&b, "\n### %s — %s\n\n", nomeUsuario(c.Author), c.Created.Format(time.RFC3339))
			b.WriteString(reescreveImagens(md.Clean(c.Text), locais))
			b.WriteString("\n")
		}
	}

	return os.WriteFile(completo, []byte(b.String()), 0o644)
}

// reescreveImagens troca as referências ao nome do anexo pelo caminho local.
func reescreveImagens(texto string, locais map[string]string) string {
	for nome, caminho := range locais {
		texto = strings.ReplaceAll(texto, "("+nome+")", "("+caminho+")")
	}
	return texto
}

// anexosNaoBaixados lista o que ficou só como link (vídeos, PDFs, arquivos grandes).
func anexosNaoBaixados(i youtrack.Issue, locais map[string]string, site string) []string {
	todos := append([]youtrack.Attachment{}, i.Attachments...)
	for _, c := range i.Comments {
		todos = append(todos, c.Attachments...)
	}

	var linhas []string
	for _, a := range todos {
		if _, baixado := locais[a.Name]; baixado {
			continue
		}
		linhas = append(linhas, fmt.Sprintf("[%s](%s%s) — %s, %s",
			a.Name, site, a.URL, a.MimeType, tamanhoLegivel(a.Size)))
	}
	return linhas
}

func tamanhoLegivel(bytes int64) string {
	switch {
	case bytes >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(bytes)/(1<<20))
	case bytes >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(bytes)/(1<<10))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func nomeUsuario(u *youtrack.User) string {
	if u == nil {
		return "desconhecido"
	}
	if u.FullName != "" {
		return u.FullName
	}
	return u.Login
}

// yamlString só usa aspas quando o valor exigiria — valores simples ficam
// grepáveis (`state: To Do` em vez de `state: "To Do"`).
func yamlString(s string) string {
	simples := s != "" &&
		!strings.ContainsAny(s, ":#\"'\n\t{}[]&*!|>%@`,") &&
		strings.TrimSpace(s) == s
	if simples {
		return s
	}
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func (s *Store) carregaIndice() (indice, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, nomeIndice))
	if errors.Is(err, fs.ErrNotExist) {
		return indice{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lendo índice do cache: %w", err)
	}

	var idx indice
	if err := json.Unmarshal(data, &idx); err != nil {
		return indice{}, nil
	}
	return idx, nil
}

func (s *Store) salvaIndice(idx indice) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.Dir, nomeIndice), data, 0o644)
}

func (s *Store) escreveIndex(idx indice) error {
	porProjeto := map[string][]string{}
	for id, e := range idx {
		porProjeto[e.Project] = append(porProjeto[e.Project], id)
	}

	projetos := make([]string, 0, len(porProjeto))
	for p := range porProjeto {
		projetos = append(projetos, p)
	}
	sort.Strings(projetos)

	var b strings.Builder
	b.WriteString("# Minhas issues — YouTrack\n\n")
	fmt.Fprintf(&b, "%d issues sincronizadas de %s.\n", len(idx), strings.TrimSuffix(s.SiteURL, "/"))

	for _, projeto := range projetos {
		fmt.Fprintf(&b, "\n## %s\n\n", projeto)

		ids := porProjeto[projeto]
		sort.Strings(ids)
		for _, id := range ids {
			e := idx[id]
			estado := e.State
			if estado == "" {
				estado = "-"
			}
			fmt.Fprintf(&b, "- [%s %s](%s) — %s\n", id, e.Title, filepath.ToSlash(e.Path), estado)
		}
	}

	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.Dir, "INDEX.md"), []byte(b.String()), 0o644)
}

// DefaultDir é o diretório padrão do cache local de issues.
func DefaultDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("localizando diretório de dados: %w", err)
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "youtrack-cli", "issues"), nil
}
