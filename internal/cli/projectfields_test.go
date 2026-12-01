package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const camposComObrigatoriosJSON = `[
	{"$type":"EnumProjectCustomField","canBeEmpty":false,"defaultValues":[{"name":"Ajuda"}],
	 "field":{"name":"Type","fieldType":{"isMultiValue":false}},
	 "bundle":{"values":[{"name":"Análise"},{"name":"Bug"},{"name":"Ajuda"},{"name":"Bomba"},{"name":"Gestão"}]}},
	{"$type":"EnumProjectCustomField","canBeEmpty":false,"defaultValues":[],
	 "field":{"name":"Client","fieldType":{"isMultiValue":true}},
	 "bundle":{"values":[{"name":"TRW"},{"name":"MAC"}]}},
	{"$type":"UserProjectCustomField","canBeEmpty":true,"defaultValues":[],
	 "field":{"name":"Assignee","fieldType":{"isMultiValue":false}},
	 "bundle":{"aggregatedUsers":[{"login":"maria","fullName":"Maria Silva"}]}},
	{"$type":"SimpleProjectCustomField","canBeEmpty":true,
	 "field":{"name":"Liive ID","fieldType":{"isMultiValue":false}}}
]`

func TestProjectFields_MostraObrigatorioPadraoEValores(t *testing.T) {
	out, err := executaContra(t, respondeCampos(camposComObrigatoriosJSON), "project", "fields", "wtf")
	if err != nil {
		t.Fatalf("erro = %v (saída: %s)", err, out)
	}
	linhas := map[string][]string{
		"Type":     {"enum", "sim", "Ajuda", "Análise, Bug, Ajuda", "(+2)"},
		"Client":   {"enum[]", "sim", "TRW, MAC"},
		"Assignee": {"user", "não", "1 usuário"},
		"Liive ID": {"simple", "não"},
	}
	for campo, trechos := range linhas {
		linha := linhaQueComeca(out, campo)
		for _, trecho := range trechos {
			if !strings.Contains(linha, trecho) {
				t.Errorf("linha de %s = %q, quero conter %q", campo, linha, trecho)
			}
		}
	}
}

func TestProjectFields_JSONTrazObrigatorioEPadrao(t *testing.T) {
	out, err := executaContra(t, respondeCampos(camposComObrigatoriosJSON), "project", "fields", "WTF", "--json")
	if err != nil {
		t.Fatalf("erro = %v", err)
	}
	var campos []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &campos); err != nil {
		t.Fatalf("saída não é JSON: %v (%q)", err, out)
	}
	if string(campos[1]["canBeEmpty"]) != "false" || !strings.Contains(string(campos[0]["defaultValues"]), "Ajuda") {
		t.Errorf("campos = %s", out)
	}
}

func TestProjectFields_SemChave_Falha(t *testing.T) {
	if _, err := executaContra(t, respondeCampos(camposComObrigatoriosJSON), "project", "fields"); err == nil {
		t.Error("erro = nil, quero erro sem a chave do projeto")
	}
}

// respondeCampos serve a lista de projetos e os campos do WTF (0-444).
func respondeCampos(campos string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/admin/projects":
			_, _ = w.Write([]byte(`[{"id":"0-444","shortName":"WTF","name":"N2"}]`))
		case "/api/admin/projects/0-444/customFields":
			_, _ = w.Write([]byte(campos))
		default:
			http.NotFound(w, r)
		}
	}
}

func linhaQueComeca(saida, prefixo string) string {
	for _, l := range strings.Split(saida, "\n") {
		if strings.HasPrefix(l, prefixo+" ") {
			return l
		}
	}
	return ""
}
