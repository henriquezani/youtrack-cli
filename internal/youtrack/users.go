package youtrack

import (
	"context"
	"net/url"
)

const userFields = "login,fullName,email"

// User é a conta autenticada no YouTrack.
type User struct {
	Login    string `json:"login"`
	FullName string `json:"fullName"`
	Email    string `json:"email"`
	Banned   bool   `json:"banned,omitempty"`
}

// Me devolve o usuário dono do token — usado para validar as credenciais.
func (c *Client) Me(ctx context.Context) (User, error) {
	var u User
	err := c.do(ctx, "GET", "/users/me", url.Values{"fields": {userFields}}, nil, &u)
	return u, err
}
