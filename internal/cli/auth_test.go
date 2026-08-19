package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/henriquezani/youtrack-cli/internal/config"
)

// executa roda o CLI com args isolados e devolve stdout+stderr e o erro.
func executa(t *testing.T, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer
	root := NewRootCmd()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)

	err := root.Execute()
	return out.String(), err
}

func servidorYouTrack(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAuthLogin_CredenciaisValidas_SalvaConfig(t *testing.T) {
	t.Setenv("YOUTRACK_URL", "")
	t.Setenv("YOUTRACK_TOKEN", "")
	srv := servidorYouTrack(t, http.StatusOK, `{"login":"henrique","fullName":"Henrique Zani","email":"h@acme.com"}`)
	path := filepath.Join(t.TempDir(), "config.json")

	out, err := executa(t, "auth", "login", "--url", srv.URL, "--token", "perm:valido", "--config", path)
	if err != nil {
		t.Fatalf("login erro = %v (saída: %s)", err, out)
	}

	saved, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load() erro = %v", err)
	}
	if saved.Token != "perm:valido" {
		t.Errorf("token salvo = %q, quero perm:valido", saved.Token)
	}
	if saved.URL == "" {
		t.Error("URL não foi salva")
	}
	if !strings.Contains(out, "henrique") {
		t.Errorf("saída = %q, quero confirmar o usuário autenticado", out)
	}
}

func TestAuthLogin_TokenInvalido_NaoSalvaConfig(t *testing.T) {
	t.Setenv("YOUTRACK_URL", "")
	t.Setenv("YOUTRACK_TOKEN", "")
	srv := servidorYouTrack(t, http.StatusUnauthorized, `{"error":"Unauthorized","error_description":"Token is invalid"}`)
	path := filepath.Join(t.TempDir(), "config.json")

	out, err := executa(t, "auth", "login", "--url", srv.URL, "--token", "perm:ruim", "--config", path)
	if err == nil {
		t.Fatalf("login erro = nil, quero falha de autenticação (saída: %s)", out)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Error("config foi salva mesmo com token inválido")
	}
}

func TestAuthStatus_SemConfig_Falha(t *testing.T) {
	t.Setenv("YOUTRACK_URL", "")
	t.Setenv("YOUTRACK_TOKEN", "")
	path := filepath.Join(t.TempDir(), "config.json")

	out, err := executa(t, "auth", "status", "--config", path)
	if err == nil {
		t.Fatalf("status erro = nil, quero erro de não autenticado (saída: %s)", out)
	}
}

func TestAuthStatus_ComConfig_MostraUsuarioENaoVazaToken(t *testing.T) {
	t.Setenv("YOUTRACK_URL", "")
	t.Setenv("YOUTRACK_TOKEN", "")
	srv := servidorYouTrack(t, http.StatusOK, `{"login":"henrique","fullName":"Henrique Zani","email":"h@acme.com"}`)
	path := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(path, config.Config{URL: srv.URL, Token: "perm:segredo"}); err != nil {
		t.Fatal(err)
	}

	out, err := executa(t, "auth", "status", "--config", path)
	if err != nil {
		t.Fatalf("status erro = %v (saída: %s)", err, out)
	}
	if !strings.Contains(out, "henrique") {
		t.Errorf("saída = %q, quero o login", out)
	}
	if strings.Contains(out, "perm:segredo") {
		t.Errorf("saída vazou o token: %q", out)
	}
}

func TestAuthStatus_UsaVariaveisDeAmbiente(t *testing.T) {
	srv := servidorYouTrack(t, http.StatusOK, `{"login":"viaenv","fullName":"Via Env","email":"e@acme.com"}`)
	path := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("YOUTRACK_URL", srv.URL)
	t.Setenv("YOUTRACK_TOKEN", "perm:env")

	out, err := executa(t, "auth", "status", "--config", path)
	if err != nil {
		t.Fatalf("status erro = %v (saída: %s)", err, out)
	}
	if !strings.Contains(out, "viaenv") {
		t.Errorf("saída = %q, quero o login vindo do ambiente", out)
	}
}

func TestAuthLogout_RemoveConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(path, config.Config{URL: "https://acme.youtrack.cloud", Token: "perm:x"}); err != nil {
		t.Fatal(err)
	}

	if _, err := executa(t, "auth", "logout", "--config", path); err != nil {
		t.Fatalf("logout erro = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("config continua no disco depois do logout")
	}
}

func TestAuthLogout_SemConfig_NaoFalha(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if _, err := executa(t, "auth", "logout", "--config", path); err != nil {
		t.Fatalf("logout sem config erro = %v, quero nil", err)
	}
}
