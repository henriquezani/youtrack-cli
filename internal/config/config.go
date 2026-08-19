// Package config carrega e persiste as credenciais do youtrack-cli.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Config são as credenciais de acesso a uma instância do YouTrack.
type Config struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// DefaultPath devolve o caminho do arquivo de configuração, respeitando
// XDG_CONFIG_HOME.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("localizando diretório de configuração: %w", err)
	}
	return filepath.Join(dir, "youtrack-cli", "config.json"), nil
}

// Load lê o arquivo de configuração. Arquivo inexistente não é erro: devolve
// uma Config vazia.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("lendo %s: %w", path, err)
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, fmt.Errorf("configuração inválida em %s: %w", path, err)
	}
	return c, nil
}

// Save grava a configuração com permissão 0600, criando o diretório se preciso.
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("criando diretório de configuração: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("serializando configuração: %w", err)
	}

	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("gravando %s: %w", path, err)
	}
	return nil
}

// Resolve aplica a precedência flag > variável de ambiente > arquivo, campo a campo.
func Resolve(file, flags Config) Config {
	return Config{
		URL:   firstNonEmpty(flags.URL, os.Getenv("YOUTRACK_URL"), file.URL),
		Token: firstNonEmpty(flags.Token, os.Getenv("YOUTRACK_TOKEN"), file.Token),
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
