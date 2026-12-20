package repo

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/maadiii/hexa"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/domains/auth"
	"github.com/maadiii/payments/internal/infrastructures/persistency"
	"github.com/maadiii/payments/internal/infrastructures/persistency/db"
)

var _ port.AuthRepo = (*authRepo)(nil)

type authRepo struct {
	q db.Querier
}

func NewAuthRepo(dbtx hexa.DBTX) *authRepo {
	return &authRepo{db.New(dbtx)}
}

// CreateUser implements [port.AuthRepo].
func (a *authRepo) CreateUser(ctx context.Context, email string, hashedPassword string) (auth.User, error) {
	user, err := a.q.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: hashedPassword,
	})
	if persistency.IsUniqueViolation(err) {
		return auth.User{}, errors.AlreadyExists("email")
	}

	return auth.User{
		ID:        user.ID,
		Email:     email,
		CreatedAt: user.CreatedAt,
	}, nil
}

// UserByEmail implements [port.AuthRepo].
func (a *authRepo) UserByEmail(ctx context.Context, email string) (auth.User, error) {
	u, err := a.q.GetUser(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, errors.NotFound("email")
	}
	if err != nil {
		return auth.User{}, errors.Wrap(err)
	}

	user := auth.User{
		ID:             u.ID,
		HashedPassword: u.PasswordHash,
		Email:          u.Email,
		CreatedAt:      u.CreatedAt,
	}

	return user, nil
}

// UserByID implements [port.AuthRepo].
func (a *authRepo) UserByID(ctx context.Context, id string) (auth.User, error) {
	u, err := a.q.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, errors.NotFound("user id")
	}

	return auth.User{
		ID:             u.ID,
		Email:          u.Email,
		HashedPassword: u.PasswordHash,
		CreatedAt:      u.CreatedAt,
	}, nil
}
