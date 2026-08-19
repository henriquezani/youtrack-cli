package kb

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

// Fonte entrega artigos ao Sync — normalmente Client.EachArticle.
type Fonte func(func(youtrack.Article) error) error

// Store é o diretório local onde a base de conhecimento é materializada.
type Store struct {
	Dir     string
	SiteURL string
}

// Result resume o que o Sync fez.
type Result struct {
	Total     int
	Escritos  int
	Ignorados int
}

type entrada struct {
	Updated time.Time `json:"updated"`
	Path    string    `json:"path"`
	Title   string    `json:"title"`
	Project string    `json:"project"`
	Parent  string    `json:"parent,omitempty"`
}

type indice map[string]entrada

// Sync escreve/atualiza os artigos no disco e regenera o INDEX.md.
// Artigos cujo `updated` não mudou desde o último sync são ignorados.
func (s *Store) Sync(fonte Fonte) (Result, error) {
	var res Result

	anterior, err := s.carregaIndice()
	if err != nil {
		return res, err
	}
	atual := make(indice, len(anterior))

	err = fonte(func(a youtrack.Article) error {
		res.Total++

		destino := s.caminhoRelativo(a)
		nova := entrada{
			Updated: a.Updated.Time,
			Path:    destino,
			Title:   a.Summary,
			Project: a.Project.ShortName,
			Parent:  a.ParentArticle.IDReadable,
		}
		atual[a.IDReadable] = nova

		antiga, existia := anterior[a.IDReadable]
		if existia && antiga.Path == destino && antiga.Updated.Equal(nova.Updated) {
			if _, err := os.Stat(filepath.Join(s.Dir, destino)); err == nil {
				res.Ignorados++
				return nil
			}
		}

		if err := s.escreveArtigo(destino, a); err != nil {
			return err
		}
		// Artigo renomeado deixa um arquivo órfão para trás.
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

func (s *Store) caminhoRelativo(a youtrack.Article) string {
	projeto := md.Slug(a.Project.ShortName)
	if projeto == "sem-titulo" {
		projeto = "outros"
	}
	return filepath.Join(strings.ToUpper(projeto), a.IDReadable+"-"+md.Slug(a.Summary)+".md")
}

func (s *Store) escreveArtigo(destino string, a youtrack.Article) error {
	completo := filepath.Join(s.Dir, destino)
	if err := os.MkdirAll(filepath.Dir(completo), 0o755); err != nil {
		return fmt.Errorf("criando diretório: %w", err)
	}

	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", a.IDReadable)
	fmt.Fprintf(&b, "title: %s\n", yamlString(a.Summary))
	fmt.Fprintf(&b, "project: %s\n", a.Project.ShortName)
	if a.ParentArticle.IDReadable != "" {
		fmt.Fprintf(&b, "parent: %s\n", a.ParentArticle.IDReadable)
	}
	fmt.Fprintf(&b, "url: %s/articles/%s\n", strings.TrimSuffix(s.SiteURL, "/"), a.IDReadable)
	if !a.Updated.IsZero() {
		fmt.Fprintf(&b, "updated: %s\n", a.Updated.Format(time.RFC3339))
	}
	b.WriteString("---\n\n")
	b.WriteString(md.Clean(a.Content))
	b.WriteString("\n")

	return os.WriteFile(completo, []byte(b.String()), 0o644)
}

// yamlString evita quebrar o frontmatter com títulos que têm ":" ou aspas.
func yamlString(s string) string {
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
		// Índice corrompido não é fatal: refaz o sync inteiro.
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

// escreveIndex gera o INDEX.md: o mapa da base, com a hierarquia pai→filho.
func (s *Store) escreveIndex(idx indice) error {
	filhos := make(map[string][]string)
	projetos := make(map[string][]string)

	for id, e := range idx {
		if _, temPai := idx[e.Parent]; temPai && e.Parent != "" {
			filhos[e.Parent] = append(filhos[e.Parent], id)
			continue
		}
		projetos[e.Project] = append(projetos[e.Project], id)
	}

	ordena := func(ids []string) {
		sort.Slice(ids, func(i, j int) bool {
			if idx[ids[i]].Title != idx[ids[j]].Title {
				return idx[ids[i]].Title < idx[ids[j]].Title
			}
			return ids[i] < ids[j]
		})
	}

	nomes := make([]string, 0, len(projetos))
	for p := range projetos {
		nomes = append(nomes, p)
	}
	sort.Strings(nomes)

	var b strings.Builder
	b.WriteString("# Base de conhecimento — YouTrack\n\n")
	fmt.Fprintf(&b, "%d artigos sincronizados de %s.\n", len(idx), strings.TrimSuffix(s.SiteURL, "/"))
	b.WriteString("Use grep neste diretório para localizar conceitos; cada arquivo tem o link original no frontmatter.\n")

	var escreve func(id string, nivel int)
	escreve = func(id string, nivel int) {
		e := idx[id]
		fmt.Fprintf(&b, "%s- [%s %s](%s)\n",
			strings.Repeat("  ", nivel), id, e.Title, filepath.ToSlash(e.Path))

		lista := filhos[id]
		ordena(lista)
		for _, filho := range lista {
			escreve(filho, nivel+1)
		}
	}

	for _, projeto := range nomes {
		fmt.Fprintf(&b, "\n## %s\n\n", projeto)
		raizes := projetos[projeto]
		ordena(raizes)
		for _, id := range raizes {
			escreve(id, 0)
		}
	}

	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.Dir, "INDEX.md"), []byte(b.String()), 0o644)
}

// DefaultDir é o diretório padrão do cache local da base de conhecimento.
func DefaultDir() (string, error) {
	base, err := os.UserCacheDir()
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		base, err = dataHome, nil
	} else if home, errHome := os.UserHomeDir(); errHome == nil {
		base, err = filepath.Join(home, ".local", "share"), nil
	}
	if err != nil {
		return "", fmt.Errorf("localizando diretório de dados: %w", err)
	}
	return filepath.Join(base, "youtrack-cli", "kb"), nil
}
