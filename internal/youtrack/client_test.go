package youtrack

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNew_NormalizaBaseURL(t *testing.T) {
	tests := []struct {
		nome  string
		entra string
		quero string
	}{
		{"sem sufixo", "https://acme.youtrack.cloud", "https://acme.youtrack.cloud/api"},
		{"barra no fim", "https://acme.youtrack.cloud/", "https://acme.youtrack.cloud/api"},
		{"ja com /api", "https://acme.youtrack.cloud/api", "https://acme.youtrack.cloud/api"},
		{"self-hosted com context path", "https://ci.acme.com/youtrack", "https://ci.acme.com/youtrack/api"},
		{"sem esquema vira https", "acme.youtrack.cloud", "https://acme.youtrack.cloud/api"},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			c, err := New(tt.entra, "perm:token")
			if err != nil {
				t.Fatalf("New() erro = %v", err)
			}
			if c.BaseURL() != tt.quero {
				t.Errorf("BaseURL() = %q, quero %q", c.BaseURL(), tt.quero)
			}
		})
	}
}

func TestNew_SemURLOuToken_RetornaErro(t *testing.T) {
	if _, err := New("", "perm:token"); err == nil {
		t.Error("New() sem URL: erro = nil, quero erro")
	}
	if _, err := New("https://acme.youtrack.cloud", ""); err == nil {
		t.Error("New() sem token: erro = nil, quero erro")
	}
}

func TestMe_EnviaAuthorizationEFields(t *testing.T) {
	var gotPath, gotAuth, gotAccept, gotFields string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotAccept = r.Header.Get("Accept")
		gotFields = r.URL.Query().Get("fields")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"login":"henrique","fullName":"Henrique Zani","email":"h@acme.com"}`))
	}))
	defer srv.Close()

	c, err := New(srv.URL, "perm:segredo")
	if err != nil {
		t.Fatalf("New() erro = %v", err)
	}

	user, err := c.Me(context.Background())
	if err != nil {
		t.Fatalf("Me() erro = %v", err)
	}

	if gotPath != "/api/users/me" {
		t.Errorf("path = %q, quero /api/users/me", gotPath)
	}
	if gotAuth != "Bearer perm:segredo" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept = %q, quero application/json", gotAccept)
	}
	if gotFields == "" {
		t.Error("fields vazio: a API do YouTrack devolve resposta vazia sem esse parâmetro")
	}
	if user.Login != "henrique" || user.FullName != "Henrique Zani" || user.Email != "h@acme.com" {
		t.Errorf("Me() = %+v", user)
	}
}

func TestMe_401_RetornaErrUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"Unauthorized","error_description":"Token is invalid"}`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:invalido")

	_, err := c.Me(context.Background())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me() erro = %v, quero ErrUnauthorized", err)
	}
	if strings.Contains(err.Error(), "perm:invalido") {
		t.Error("mensagem de erro vazou o token")
	}
}

func TestDo_ErroHTTP_IncluiDescricaoDaAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"Not Found","error_description":"Issue not found"}`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	_, err := c.Me(context.Background())
	if err == nil {
		t.Fatal("erro = nil, quero erro 404")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("erro = %T, quero *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, quero 404", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Error(), "Issue not found") {
		t.Errorf("Error() = %q, quero conter a descrição da API", apiErr.Error())
	}
}

func TestDo_RespostaNaoJSON_RetornaErroLegivel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>502 Bad Gateway</html>"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	_, err := c.Me(context.Background())
	if err == nil {
		t.Fatal("erro = nil, quero erro 502")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadGateway {
		t.Errorf("erro = %v, quero *APIError com 502", err)
	}
}

func TestSiteURL_RemoveSufixoAPI(t *testing.T) {
	c, err := New("https://acme.youtrack.cloud/api", "perm:token")
	if err != nil {
		t.Fatalf("New() erro = %v", err)
	}
	if got := c.SiteURL(); got != "https://acme.youtrack.cloud" {
		t.Errorf("SiteURL() = %q, quero https://acme.youtrack.cloud", got)
	}
}
