package youtrack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIssueAttachments_BuscaAnexosDaIssueComCamposDeDownload(t *testing.T) {
	var gotPath, gotFields string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotFields = r.URL.Query().Get("fields")
		_, _ = w.Write([]byte(`[
			{"name":"CONEMB-50.pdf","size":2048,"mimeType":"application/pdf","url":"/api/files/8-1?sign=abc"},
			{"name":"image7.png","size":512,"mimeType":"image/png","url":"/api/files/8-2?sign=def"}
		]`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	anexos, err := c.IssueAttachments(context.Background(), " SMP-2517 ")
	if err != nil {
		t.Fatalf("IssueAttachments() erro = %v", err)
	}

	if gotPath != "/api/issues/SMP-2517/attachments" {
		t.Errorf("path = %q, quero /api/issues/SMP-2517/attachments", gotPath)
	}
	for _, campo := range []string{"name", "size", "mimeType", "url"} {
		if !strings.Contains(gotFields, campo) {
			t.Errorf("fields = %q, quero conter %q", gotFields, campo)
		}
	}
	if len(anexos) != 2 {
		t.Fatalf("len(anexos) = %d, quero 2", len(anexos))
	}
	if anexos[0].Name != "CONEMB-50.pdf" || anexos[0].URL != "/api/files/8-1?sign=abc" {
		t.Errorf("anexos[0] = %+v", anexos[0])
	}
}

func TestIssueAttachments_IDVazio_NaoChamaAPI(t *testing.T) {
	chamou := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamou = true
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	if _, err := c.IssueAttachments(context.Background(), "  "); err == nil {
		t.Fatal("IssueAttachments(\"  \") deveria falhar")
	}
	if chamou {
		t.Error("não deveria chamar a API com ID vazio")
	}
}
