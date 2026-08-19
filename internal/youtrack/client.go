// Package youtrack é o cliente da REST API do YouTrack.
package youtrack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Second

// ErrUnauthorized indica token ausente, inválido ou expirado (HTTP 401/403).
var ErrUnauthorized = errors.New("token inválido ou expirado — rode `youtrack auth login`")

// APIError é uma resposta HTTP de erro do YouTrack.
type APIError struct {
	StatusCode  int
	Message     string
	Description string
}

func (e *APIError) Error() string {
	detail := e.Description
	if detail == "" {
		detail = e.Message
	}
	if detail == "" {
		return fmt.Sprintf("YouTrack respondeu %d", e.StatusCode)
	}
	return fmt.Sprintf("YouTrack respondeu %d: %s", e.StatusCode, detail)
}

// Unwrap mapeia 401/403 para ErrUnauthorized.
func (e *APIError) Unwrap() error {
	if e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden {
		return ErrUnauthorized
	}
	return nil
}

// Client conversa com uma instância do YouTrack.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// New cria um cliente. A URL pode vir com ou sem esquema e com ou sem o sufixo /api.
func New(rawURL, token string) (*Client, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("URL da instância não configurada")
	}
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("token não configurado")
	}

	base, err := normalizeBaseURL(rawURL)
	if err != nil {
		return nil, err
	}

	return &Client{
		baseURL: base,
		token:   token,
		http:    &http.Client{Timeout: defaultTimeout},
	}, nil
}

// BaseURL é a raiz da API, sempre terminando em /api.
func (c *Client) BaseURL() string { return c.baseURL }

func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("URL inválida %q: %w", raw, err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("URL inválida %q: host ausente", raw)
	}

	u.Path = strings.TrimSuffix(u.Path, "/")
	if !strings.HasSuffix(u.Path, "/api") {
		u.Path += "/api"
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

// do executa uma requisição na API e decodifica a resposta em out (se não for nil).
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		// O YouTrack espera $top/$skip literais; url.Values os encodaria como %24.
		endpoint += "?" + strings.ReplaceAll(query.Encode(), "%24", "$")
	}

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("serializando corpo da requisição: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return fmt.Errorf("montando requisição: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("chamando %s: %w", redact(endpoint), err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("lendo resposta: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return newAPIError(resp.StatusCode, data)
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("resposta inesperada da API: %w", err)
	}
	return nil
}

func newAPIError(status int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: status}

	var payload struct {
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		apiErr.Message = payload.Error
		apiErr.Description = payload.Description
	}
	return apiErr
}

// redact evita que credenciais em query string apareçam em mensagens de erro.
func redact(endpoint string) string {
	if i := strings.Index(endpoint, "?"); i >= 0 {
		return endpoint[:i]
	}
	return endpoint
}

// SiteURL é a raiz da instância (sem o sufixo /api) — útil para montar links.
func (c *Client) SiteURL() string {
	return strings.TrimSuffix(c.baseURL, "/api")
}

// Download baixa um arquivo a partir de um caminho relativo devolvido pela API
// (ex.: /api/files/8-1?sign=...), preservando a query string de assinatura.
func (c *Client) Download(ctx context.Context, caminho string) ([]byte, error) {
	endpoint := strings.TrimSuffix(c.baseURL, "/api") + caminho

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("montando requisição de download: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("baixando %s: %w", redact(endpoint), err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("lendo arquivo: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, newAPIError(resp.StatusCode, data)
	}
	return data, nil
}
