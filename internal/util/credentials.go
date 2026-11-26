package util

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

func ValidateCredentials(email, password, name string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		return "", errors.New("valid email required")
	}
	if len(password) < 12 || len(password) > 72 {
		return "", errors.New("password must be 12 to 72 bytes")
	}
	if !utf8.ValidString(name) || len(strings.TrimSpace(name)) == 0 || utf8.RuneCountInString(name) > 100 {
		return "", errors.New("username must be 1 to 100 characters")
	}
	return email, nil
}
