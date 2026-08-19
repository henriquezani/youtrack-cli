package youtrack

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProjects_EnviaFieldsETop(t *testing.T) {
	var gotPath, gotFields, gotRawQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotFields = r.URL.Query().Get("fields")
		gotRawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`[
			{"id":"0-1","name":"Backend","shortName":"BE","archived":false},
			{"id":"0-2","name":"Mobile","shortName":"MOB","archived":true}
		]`))
	}))
	defer srv.Close()

	c, _ := New(srv.URL, "perm:token")

	projects, err := c.Projects(context.Background(), 50)
	if err != nil {
		t.Fatalf("Projects() erro = %v", err)
	}

	if gotPath != "/api/admin/projects" {
		t.Errorf("path = %q, quero /api/admin/projects", gotPath)
	}
	if !strings.Contains(gotFields, "shortName") {
		t.Errorf("fields = %q, quero conter shortName", gotFields)
	}
	// O YouTrack espera $top literal; encodar como %24top é fonte comum de bug.
	if !strings.Contains(gotRawQuery, "$top=50") {
		t.Errorf("query = %q, quero conter $top=50", gotRawQuery)
	}

	if len(projects) != 2 {
		t.Fatalf("len(projects) = %d, quero 2", len(projects))
	}
	if projects[0].ID != "0-1" || projects[0].ShortName != "BE" || projects[0].Name != "Backend" {
		t.Errorf("projects[0] = %+v", projects[0])
	}
	if !projects[1].Archived {
		t.Error("projects[1].Archived = false, quero true")
	}
}
