package auth

import (
	"net/mail"
	"strings"
	"unicode"

	"github.com/maadiii/hexa/errors"
)

// NormalizeEmail validates an address and returns its canonical form.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || len(s) > maxEmailLen {
		return "", errors.BadRequest("invalid email")
	}

	return s, nil
}

// ValidateNewPassword applies the policy at registration, not at login.
func ValidateNewPassword(s string) error { //nolint
	var upper, lower, digit, special bool
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			special = true
		}
	}

	if len(s) < minPasswordLen || len(s) > maxPasswordLen || !upper || !lower || !digit || !special {
		return errors.BadRequest("weak password")
	}

	return nil
}

const (
	maxEmailLen    = 255
	minPasswordLen = 8
	maxPasswordLen = 72
)
