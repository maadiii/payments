package port

import (
	"context"
	"time"

	"github.com/maadiii/payments/internal/domains/auth"
)

type AuthService interface {
	Register(ctx context.Context, cmd Credentials) (Tokens, error)
	Login(ctx context.Context, cmd Credentials) (Tokens, error)
	Refresh(ctx context.Context, cmd Refresh) (Tokens, error)
	Me(ctx context.Context, _ Me) (auth.User, error)
}

type AuthRepo interface {
	CreateUser(ctx context.Context, email string, hashedPassword string) (auth.User, error)
	UserByEmail(ctx context.Context, email string) (auth.User, error)
	UserByID(ctx context.Context, id string) (auth.User, error)
}

type Credentials struct {
	Email    string
	Password string
}

type Tokens struct {
	Access     string
	Refresh    string
	AccessTtl  time.Duration
	RefreshTtl time.Duration
}

type Refresh struct {
	Token string
}

type Me struct {
	UserID string
}

type MeResult struct {
	ID        string
	Email     string
	CreatedAt time.Time
}
