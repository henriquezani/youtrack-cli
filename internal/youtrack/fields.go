package youtrack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

const projectFieldFields = "$type,canBeEmpty,defaultValues(name),field(name,fieldType(isMultiValue))," +
	"bundle(values(name),aggregatedUsers(login,fullName,email,banned))"

// BundleValue é um valor possível de um campo de enum, estado ou versão.
type BundleValue struct {
	Name string `json:"name"`
}

// ProjectField é um campo customizado como está configurado no projeto.
type ProjectField struct {
	Kind          string        `json:"$type"`
	CanBeEmpty    bool          `json:"canBeEmpty"`
	DefaultValues []BundleValue `json:"defaultValues,omitempty"`
	Field         struct {
		Name      string `json:"name"`
		FieldType struct {
			IsMultiValue bool `json:"isMultiValue"`
		} `json:"fieldType"`
	} `json:"field"`
	Bundle struct {
		Values []BundleValue `json:"values"`
		Users  []User        `json:"aggregatedUsers"`
	} `json:"bundle"`
}

// IssueFieldValue é o valor de um campo customizado no corpo de criação da issue.
type IssueFieldValue struct {
	Kind  string          `json:"$type"`
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// issueFieldShape diz como o valor de um tipo de campo do projeto vai no corpo da issue.
// key vazio significa valor escalar (texto puro); bundle diz se o valor é conferido
// contra a lista do projeto.
type issueFieldShape struct {
	single, multi, key string
	bundle             bool
}

var issueFieldShapes = map[string]issueFieldShape{
	"EnumProjectCustomField":    {"SingleEnumIssueCustomField", "MultiEnumIssueCustomField", "name", true},
	"StateProjectCustomField":   {"StateIssueCustomField", "", "name", true},
	"OwnedProjectCustomField":   {"SingleOwnedIssueCustomField", "MultiOwnedIssueCustomField", "name", true},
	"VersionProjectCustomField": {"SingleVersionIssueCustomField", "MultiVersionIssueCustomField", "name", true},
	"BuildProjectCustomField":   {"SingleBuildIssueCustomField", "MultiBuildIssueCustomField", "name", true},
	"UserProjectCustomField":    {"SingleUserIssueCustomField", "MultiUserIssueCustomField", "login", false},
	"PeriodProjectCustomField":  {"PeriodIssueCustomField", "", "presentation", false},
	"SimpleProjectCustomField":  {"SimpleIssueCustomField", "", "", false},
}

// ProjectFields lista os campos customizados de um projeto, com os valores aceitos.
//
//	campos, err := c.ProjectFields(ctx, "0-444")
func (c *Client) ProjectFields(ctx context.Context, projectID string) ([]ProjectField, error) {
	query := url.Values{"fields": {projectFieldFields}, "$top": {"200"}}
	var campos []ProjectField
	path := "/admin/projects/" + url.PathEscape(projectID) + "/customFields"
	if err := c.do(ctx, "GET", path, query, nil, &campos); err != nil {
		return nil, err
	}
	return campos, nil
}

// BuildFieldValue monta o valor de um campo para o POST da issue a partir do tipo
// configurado no projeto. Valor de enum/estado volta com a grafia do projeto.
//
//	v, err := BuildFieldValue(campoType, []string{"análise"}) // {"name":"Análise"}
func BuildFieldValue(pf ProjectField, valores []string) (IssueFieldValue, error) {
	shape, ok := issueFieldShapes[pf.Kind]
	if !ok {
		return IssueFieldValue{}, fmt.Errorf("campo %q: tipo %s não suportado (aceitos: enum, estado, usuário, período, texto simples)", pf.Field.Name, pf.Kind)
	}
	multi := pf.Field.FieldType.IsMultiValue && shape.multi != ""
	if !multi && len(valores) != 1 {
		return IssueFieldValue{}, fmt.Errorf("campo %q aceita um valor só; recebi %d: %s", pf.Field.Name, len(valores), strings.Join(valores, ", "))
	}
	valores, err := canonicalValues(pf, shape, valores)
	if err != nil {
		return IssueFieldValue{}, err
	}
	kind := shape.single
	if multi {
		kind = shape.multi
	}
	return IssueFieldValue{Kind: kind, Name: pf.Field.Name, Value: encodeFieldValue(shape.key, valores, multi)}, nil
}

// canonicalValues troca cada valor pela grafia do projeto: o nome do bundle nos campos
// de lista e o login nos campos de usuário (quando o projeto informa quem é aceito).
func canonicalValues(pf ProjectField, shape issueFieldShape, valores []string) ([]string, error) {
	if shape.key == "login" && len(pf.Bundle.Users) > 0 {
		return resolveUsers(pf, valores)
	}
	if !shape.bundle {
		return valores, nil
	}
	return canonicalBundleValues(pf, valores)
}

func canonicalBundleValues(pf ProjectField, valores []string) ([]string, error) {
	canonicos := make([]string, 0, len(valores))
	for _, v := range valores {
		achado, ok := findBundleValue(pf.Bundle.Values, v)
		if !ok {
			return nil, fmt.Errorf("valor %q inválido para o campo %q; esperado um de: %s", v, pf.Field.Name, bundleNames(pf.Bundle.Values))
		}
		canonicos = append(canonicos, achado)
	}
	return canonicos, nil
}

func resolveUsers(pf ProjectField, valores []string) ([]string, error) {
	logins := make([]string, 0, len(valores))
	for _, v := range valores {
		login, err := ResolveUser(pf.Bundle.Users, pf.Field.Name, v)
		if err != nil {
			return nil, err
		}
		logins = append(logins, login)
	}
	return logins, nil
}

func findBundleValue(bundle []BundleValue, valor string) (string, bool) {
	for _, b := range bundle {
		if strings.EqualFold(b.Name, strings.TrimSpace(valor)) {
			return b.Name, true
		}
	}
	return "", false
}

func bundleNames(bundle []BundleValue) string {
	nomes := make([]string, 0, len(bundle))
	for _, b := range bundle {
		nomes = append(nomes, b.Name)
	}
	return strings.Join(nomes, ", ")
}

// encodeFieldValue serializa os valores no formato que o YouTrack espera para o tipo.
// Marshal de string e de map[string]string não falha, por isso o erro é descartado.
func encodeFieldValue(key string, valores []string, multi bool) json.RawMessage {
	if key == "" {
		raw, _ := json.Marshal(valores[0])
		return raw
	}
	objetos := make([]map[string]string, 0, len(valores))
	for _, v := range valores {
		objetos = append(objetos, map[string]string{key: v})
	}
	if multi {
		raw, _ := json.Marshal(objetos)
		return raw
	}
	raw, _ := json.Marshal(objetos[0])
	return raw
}
