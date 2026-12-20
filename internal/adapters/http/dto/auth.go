//go:generate go tool goverter gen -g "output:file ./mapper/gen.go" -g "output:package github.com/maadiii/payments/internal/adapters/rest/dto/mapper" -g "extend ToTime" -g "extend ToDuration" -g "extend ToBalanceRs" .
package dto

import (
	"time"

	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/domains/auth"
)

type AuthMapper struct {
	Register MapperRegister
	Login    MapperLogin
	Refresh  MapperRefresh
	Me       MapperMe
}

func NewAuthMapper(
	register MapperRegister,
	login MapperLogin,
	refresh MapperRefresh,
	me MapperMe,
) *AuthMapper {
	return &AuthMapper{register, login, refresh, me}
}

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type Tokens struct {
	Access     string        `json:"access"`
	Refresh    string        `json:"refresh"`
	AccessTtl  time.Duration `json:"accessTtl"`
	RefreshTtl time.Duration `json:"refreshTtl"`
}

type Credentials struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72,password"`
}

type Refresh struct {
	Token string `json:"token" validate:"required,max=512"`
}

type Me struct {
	UserID string `header:"X-User-Id" validate:"required"`
}

type MeResult struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// goverter:converter
// goverter:name Register
type MapperRegister interface {
	ToDomain(Credentials) port.Credentials
	FromDomain(port.Tokens) Tokens
}

// goverter:converter
// goverter:name Login
type MapperLogin interface {
	ToDomain(Credentials) port.Credentials
	FromDomain(port.Tokens) Tokens
}

// goverter:converter
// goverter:name Refresh
type MapperRefresh interface {
	ToDomain(Refresh) port.Refresh
	FromDomain(port.Tokens) Tokens
}

// goverter:converter
// goverter:name Me
type MapperMe interface {
	ToDomain(Me) port.Me
	FromDomain(auth.User) User
}

func ToDuration(d time.Duration) time.Duration {
	return d
}

func ToTime(t time.Time) time.Time {
	return t
}
