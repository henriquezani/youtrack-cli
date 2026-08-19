package kb

import (
	"regexp"
	"strings"
)

const slugMaxLen = 60

// acentos cobre o latim usado em pt-BR sem depender de golang.org/x/text.
var acentos = strings.NewReplacer(
	"á", "a", "à", "a", "ã", "a", "â", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "õ", "o", "ô", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

var naoAlfanumerico = regexp.MustCompile(`[^a-z0-9]+`)

// Slug transforma o título do artigo em nome de arquivo seguro: sem acento,
// sem emoji, sem separador de diretório.
func Slug(titulo string) string {
	s := acentos.Replace(strings.ToLower(titulo))
	s = naoAlfanumerico.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")

	if len(s) > slugMaxLen {
		s = s[:slugMaxLen]
		if i := strings.LastIndex(s, "-"); i > 0 {
			s = s[:i]
		}
	}

	if s == "" {
		return "sem-titulo"
	}
	return s
}
