package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"github.com/henriquezani/youtrack-cli/internal/config"
	"github.com/henriquezani/youtrack-cli/internal/youtrack"
)

func newAuthCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Gerencia as credenciais de acesso ao YouTrack",
	}
	cmd.AddCommand(newAuthLoginCmd(o), newAuthStatusCmd(o), newAuthLogoutCmd(o))
	return cmd
}

func newAuthLoginCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Autentica numa instância e salva as credenciais",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			creds, err := o.creds()
			if err != nil {
				return err
			}
			if creds.URL == "" {
				return errors.New("informe a URL da instância com --url (ex.: https://acme.youtrack.cloud)")
			}
			if creds.Token == "" {
				return errors.New("informe o token permanente com --token (ex.: perm:...)")
			}

			client, err := youtrack.New(creds.URL, creds.Token)
			if err != nil {
				return err
			}
			user, err := client.Me(cmd.Context())
			if err != nil {
				return err
			}

			// Só persiste depois que a API confirmou as credenciais.
			creds.URL = client.BaseURL()
			path, err := o.resolvePath()
			if err != nil {
				return err
			}
			if err := config.Save(path, creds); err != nil {
				return err
			}

			return escreveUsuario(cmd, o, user, client.BaseURL(), path)
		},
	}
}

func newAuthStatusCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Mostra quem está autenticado e em qual instância",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := o.client()
			if err != nil {
				return err
			}
			user, err := client.Me(cmd.Context())
			if err != nil {
				return err
			}

			path, err := o.resolvePath()
			if err != nil {
				return err
			}
			return escreveUsuario(cmd, o, user, client.BaseURL(), path)
		},
	}
}

func newAuthLogoutCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove as credenciais salvas",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := o.resolvePath()
			if err != nil {
				return err
			}
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("removendo %s: %w", path, err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "credenciais removidas")
			return nil
		},
	}
}

// escreveUsuario imprime a identidade autenticada — nunca o token.
func escreveUsuario(cmd *cobra.Command, o *options, user youtrack.User, baseURL, path string) error {
	out := cmd.OutOrStdout()

	if o.json {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]string{
			"login":    user.Login,
			"fullName": user.FullName,
			"email":    user.Email,
			"url":      baseURL,
			"config":   path,
		})
	}

	fmt.Fprintf(out, "autenticado em %s\n", baseURL)
	fmt.Fprintf(out, "usuário: %s", user.Login)
	if user.FullName != "" {
		fmt.Fprintf(out, " (%s)", user.FullName)
	}
	fmt.Fprintln(out)
	if user.Email != "" {
		fmt.Fprintf(out, "email: %s\n", user.Email)
	}
	fmt.Fprintf(out, "config: %s\n", path)
	return nil
}
