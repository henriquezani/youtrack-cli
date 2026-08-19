// Package kb materializa a base de conhecimento do YouTrack em arquivos locais.
package kb

import (
	"regexp"
	"strings"
)

var (
	comentarioHTML = regexp.MustCompile(`(?s)<!--.*?-->`)
	tagHTML        = regexp.MustCompile(`(?s)</?[a-zA-Z][^>]*>`)
	espacoInterno  = regexp.MustCompile(`([^\s])[ \t]{2,}`)
	linhasEmBranco = regexp.MustCompile(`\n{3,}`)
)

var entidades = strings.NewReplacer(
	"&nbsp;", " ",
	"&lt;", "<",
	"&gt;", ">",
	"&quot;", `"`,
	"&#39;", "'",
	"&apos;", "'",
	"&amp;", "&", // por último: evita ressuscitar entidades já decodificadas
)

// Clean tira do conteúdo o HTML de apresentação que o YouTrack embute no
// markdown, preservando o texto e a marcação markdown.
func Clean(conteudo string) string {
	s := comentarioHTML.ReplaceAllString(conteudo, "")
	s = tagHTML.ReplaceAllString(s, "")
	s = entidades.Replace(s)

	// Colapsa espaços deixados pelas remoções sem tocar na indentação inicial
	// (que pode ser bloco de código ou lista).
	s = espacoInterno.ReplaceAllString(s, "$1 ")
	s = linhasEmBranco.ReplaceAllString(s, "\n\n")

	linhas := strings.Split(s, "\n")
	for i, l := range linhas {
		linhas[i] = strings.TrimRight(l, " \t")
	}
	return strings.TrimSpace(strings.Join(linhas, "\n"))
}
