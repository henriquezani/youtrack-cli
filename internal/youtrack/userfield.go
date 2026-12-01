package youtrack

import (
	"fmt"
	"strings"
)

// acentos tira o acento das letras do português, para "leticia" achar "Letícia".
var acentos = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c",
)

// ResolveUser acha o login de quem o campo aceita a partir de login, e-mail ou nome
// (inteiro ou trecho), sem diferenciar caixa nem acento. Banido não entra.
//
//	login, err := ResolveUser(campo.Bundle.Users, "Requestor", "Nathalia") // "nathalia.oliveira"
func ResolveUser(usuarios []User, campo, termo string) (string, error) {
	ativos := usuariosAtivos(usuarios)
	busca := normalizaBusca(termo)
	if u, ok := findExactUser(ativos, busca); ok {
		return u.Login, nil
	}
	achados := findPartialUsers(ativos, busca)
	if len(achados) == 1 {
		return achados[0].Login, nil
	}
	if len(achados) == 0 {
		return "", fmt.Errorf("usuário %q não é aceito no campo %q; aceitos: %s", termo, campo, descreveUsuarios(ativos))
	}
	return "", fmt.Errorf("usuário %q é ambíguo no campo %q; use o login ou o e-mail de um destes: %s", termo, campo, descreveUsuarios(achados))
}

func normalizaBusca(s string) string {
	return acentos.Replace(strings.ToLower(strings.TrimSpace(s)))
}

func usuariosAtivos(usuarios []User) []User {
	ativos := make([]User, 0, len(usuarios))
	for _, u := range usuarios {
		if !u.Banned {
			ativos = append(ativos, u)
		}
	}
	return ativos
}

func findExactUser(usuarios []User, busca string) (User, bool) {
	for _, u := range usuarios {
		if normalizaBusca(u.Login) == busca || normalizaBusca(u.Email) == busca || normalizaBusca(u.FullName) == busca {
			return u, true
		}
	}
	return User{}, false
}

func findPartialUsers(usuarios []User, busca string) []User {
	var achados []User
	for _, u := range usuarios {
		alvo := normalizaBusca(u.Login + " " + u.Email + " " + u.FullName)
		if strings.Contains(alvo, busca) {
			achados = append(achados, u)
		}
	}
	return achados
}

func descreveUsuarios(usuarios []User) string {
	nomes := make([]string, 0, len(usuarios))
	for _, u := range usuarios {
		nomes = append(nomes, u.FullName+" <"+u.Login+">")
	}
	return strings.Join(nomes, ", ")
}
