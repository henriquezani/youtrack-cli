package youtrack

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Timestamp é uma data do YouTrack, serializada como epoch em milissegundos.
type Timestamp struct {
	time.Time
}

// UnmarshalJSON converte epoch em milissegundos (ou null) para time.Time.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" || s == "" || s == "0" {
		t.Time = time.Time{}
		return nil
	}

	ms, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	t.Time = time.UnixMilli(ms)
	return nil
}

// MarshalJSON escreve a data em RFC 3339 (ou null), mais útil que epoch na saída.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Format(time.RFC3339))
}

// CustomField é um campo customizado; o valor é polimórfico na API do YouTrack.
type CustomField struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// String formata o valor do campo de forma legível, seja ele objeto, lista,
// escalar ou nulo. Valor desconhecido ou inválido vira string vazia.
func (f CustomField) String() string {
	return formatFieldValue(f.Value)
}

func formatFieldValue(raw json.RawMessage) string {
	if len(bytes.TrimSpace(raw)) == 0 {
		return ""
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var v any
	if err := dec.Decode(&v); err != nil {
		return ""
	}
	return formatAny(v)
}

func formatAny(v any) string {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case json.Number:
		return value.String()
	case []any:
		partes := make([]string, 0, len(value))
		for _, item := range value {
			if s := formatAny(item); s != "" {
				partes = append(partes, s)
			}
		}
		return strings.Join(partes, ", ")
	case map[string]any:
		// Ordem de preferência: enum/state, usuário, período, texto.
		for _, chave := range []string{"name", "fullName", "login", "presentation", "text"} {
			if s, ok := value[chave].(string); ok && s != "" {
				return s
			}
		}
		return ""
	default:
		return ""
	}
}
