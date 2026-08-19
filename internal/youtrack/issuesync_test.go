package youtrack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const issueComAnexoJSON = `{
	"idReadable":"BE-1","summary":"Corrigir login","description":"![](image.png) passos",
	"created":1700000000000,"updated":1700000600000,
	"project":{"shortName":"BE"},
	"reporter":{"login":"henrique"},
	"customFields":[{"name":"State","value":{"name":"To Do"}}],
	"attachments":[
		{"name":"image.png","size":145445,"mimeType":"image/png","url":"/api/files/8-1?sign=abc"},
		{"name":"video.mp4","size":13853793,"mimeType":"video/mp4","url":"/api/files/8-2?sign=def"}
	],
	"comments":[{"id":"1-1","text":"olhando","created":1700000600000,"author":{"login":"maria"},
		"attachments":[{"name":"print.png","size":1000,"mimeType":"image/png","url":"/api/files/8-3?sign=ghi"}]}]
}`

func TestEachIssue_EnviaQueryEPagina(t *testing.T) {
	var pedidos []string
	total := 150

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos = append(pedidos, r.URL.RawQuery)

		campos := r.URL.Query().Get("fields")
		for _, quero := range []string{"description", "attachments", "comments", "project"} {
			if !strings.Contains(campos, quero) {
				t.Errorf("fields sem %q: %s", quero, campos)
			}
		}
		if got := r.URL.Query().Get("query"); got != "assignee: me" {
			t.Errorf("query = %q", got)
		}

		restante := 0
		switch r.URL.Query().Get("$skip") {
		case "", "0":
			restante = 100
		case "100":
			restante = 50
		}
		itens := make([]string, 0, restante)
		for i := 0; i < restante; i++ {
			itens = append(itens, issueComAnexoJSON)
		}
		_, _ = w.Write([]byte("[" + strings.Join(itens, ",") + "]"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	var vistas int
	err := c.EachIssue(context.Background(), "assignee: me", 100, func(Issue) error {
		vistas++
		return nil
	})
	if err != nil {
		t.Fatalf("EachIssue() erro = %v", err)
	}
	if vistas != total {
		t.Errorf("issues = %d, quero %d", vistas, total)
	}
	if len(pedidos) != 2 {
		t.Errorf("requests = %d, quero 2", len(pedidos))
	}
}

func TestEachIssue_ParseiaAnexosDaIssueEDosComentarios(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("[" + issueComAnexoJSON + "]"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	var issue Issue
	if err := c.EachIssue(context.Background(), "assignee: me", 100, func(i Issue) error {
		issue = i
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if issue.Project.ShortName != "BE" {
		t.Errorf("project = %q", issue.Project.ShortName)
	}
	if len(issue.Attachments) != 2 {
		t.Fatalf("anexos = %d, quero 2", len(issue.Attachments))
	}
	a := issue.Attachments[0]
	if a.Name != "image.png" || a.Size != 145445 || a.MimeType != "image/png" || a.URL != "/api/files/8-1?sign=abc" {
		t.Errorf("anexo = %+v", a)
	}
	if !a.IsImage() {
		t.Error("image/png deveria ser imagem")
	}
	if issue.Attachments[1].IsImage() {
		t.Error("video/mp4 não é imagem")
	}
	if len(issue.Comments) != 1 || len(issue.Comments[0].Attachments) != 1 {
		t.Errorf("anexos de comentário = %+v", issue.Comments)
	}
}

func TestDownload_UsaAuthorizationEDevolveOsBytes(t *testing.T) {
	var gotPath, gotAuth, gotSign string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotSign = r.URL.Query().Get("sign")
		_, _ = w.Write([]byte("\x89PNG conteúdo binário"))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:segredo")

	data, err := c.Download(context.Background(), "/api/files/8-1?sign=abc")
	if err != nil {
		t.Fatalf("Download() erro = %v", err)
	}
	if gotPath != "/api/files/8-1" {
		t.Errorf("path = %q", gotPath)
	}
	if gotSign != "abc" {
		t.Errorf("sign = %q, quero preservar a assinatura da URL", gotSign)
	}
	if gotAuth != "Bearer perm:segredo" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if !strings.Contains(string(data), "PNG") {
		t.Errorf("conteúdo = %q", data)
	}
}

func TestDownload_ErroHTTP_RetornaAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	if _, err := c.Download(context.Background(), "/api/files/8-1"); err == nil {
		t.Fatal("erro = nil, quero erro 404")
	}
}
