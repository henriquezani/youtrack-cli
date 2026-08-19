// Package cli monta os comandos do youtrack-cli.
package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/config"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

// options são as flags globais compartilhadas entre os subcomandos.
type options struct {
	configPath string
	url        string
	token      string
	json       bool
}

// resolvePath devolve o caminho de configuração em uso.
func (o *options) resolvePath() (string, error) {
	if o.configPath != "" {
		return o.configPath, nil
	}
	return config.DefaultPath()
}

// creds aplica a precedência flag > env > arquivo.
func (o *options) creds() (config.Config, error) {
	path, err := o.resolvePath()
	if err != nil {
		return config.Config{}, err
	}
	file, err := config.Load(path)
	if err != nil {
		return config.Config{}, err
	}
	return config.Resolve(file, config.Config{URL: o.url, Token: o.token}), nil
}

// client cria um cliente autenticado a partir das credenciais resolvidas.
func (o *options) client() (*youtrack.Client, error) {
	creds, err := o.creds()
	if err != nil {
		return nil, err
	}
	if creds.URL == "" || creds.Token == "" {
		return nil, errors.New("não autenticado — rode `youtrack auth login`")
	}
	return youtrack.New(creds.URL, creds.Token)
}

// NewRootCmd monta a árvore de comandos.
func NewRootCmd() *cobra.Command {
	o := &options{}

	root := &cobra.Command{
		Use:           "youtrack",
		Short:         "CLI para a plataforma YouTrack",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVar(&o.configPath, "config", "", "caminho do arquivo de configuração")
	root.PersistentFlags().StringVar(&o.url, "url", "", "URL da instância do YouTrack (ou YOUTRACK_URL)")
	root.PersistentFlags().StringVar(&o.token, "token", "", "token permanente (ou YOUTRACK_TOKEN)")
	root.PersistentFlags().BoolVar(&o.json, "json", false, "saída em JSON")

	root.AddCommand(newAuthCmd(o), newProjectCmd(o), newIssueCmd(o), newMineCmd(o), newKBCmd(o))
	root.SetHelpCommand(newHelpCmd(root))

	return root
}

// Execute roda o CLI e devolve o código de saída do processo.
func Execute() int {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 1
	}
	return 0
}
