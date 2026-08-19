package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_ArquivoInexistente_RetornaConfigVaziaSemErro(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nao-existe.json")

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() erro = %v, quero nil", err)
	}
	if got != (Config{}) {
		t.Errorf("Load() = %+v, quero Config vazia", got)
	}
}

func TestSave_EscreveComPermissao0600_ELoadLeDeVolta(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	want := Config{URL: "https://acme.youtrack.cloud", Token: "perm:abc"}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save() erro = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() erro = %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissão = %o, quero 600", perm)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() erro = %v", err)
	}
	if got != want {
		t.Errorf("Load() = %+v, quero %+v", got, want)
	}
}

func TestLoad_JSONCorrompido_RetornaErro(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{nao sou json"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("Load() erro = nil, quero erro de parse")
	}
}

func TestResolve_Precedencia(t *testing.T) {
	file := Config{URL: "https://arquivo.youtrack.cloud", Token: "perm:arquivo"}

	tests := []struct {
		nome     string
		envURL   string
		envToken string
		flags    Config
		quero    Config
	}{
		{
			nome:  "so arquivo",
			quero: file,
		},
		{
			nome:     "env sobrescreve arquivo",
			envURL:   "https://env.youtrack.cloud",
			envToken: "perm:env",
			quero:    Config{URL: "https://env.youtrack.cloud", Token: "perm:env"},
		},
		{
			nome:     "flag sobrescreve env e arquivo",
			envURL:   "https://env.youtrack.cloud",
			envToken: "perm:env",
			flags:    Config{URL: "https://flag.youtrack.cloud", Token: "perm:flag"},
			quero:    Config{URL: "https://flag.youtrack.cloud", Token: "perm:flag"},
		},
		{
			nome:     "precedencia por campo: flag so na url",
			envToken: "perm:env",
			flags:    Config{URL: "https://flag.youtrack.cloud"},
			quero:    Config{URL: "https://flag.youtrack.cloud", Token: "perm:env"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			t.Setenv("YOUTRACK_URL", tt.envURL)
			t.Setenv("YOUTRACK_TOKEN", tt.envToken)

			if got := Resolve(file, tt.flags); got != tt.quero {
				t.Errorf("Resolve() = %+v, quero %+v", got, tt.quero)
			}
		})
	}
}

func TestDefaultPath_RespeitaXDGConfigHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	got, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() erro = %v", err)
	}
	want := filepath.Join(dir, "youtrack-cli", "config.json")
	if got != want {
		t.Errorf("DefaultPath() = %q, quero %q", got, want)
	}
}
