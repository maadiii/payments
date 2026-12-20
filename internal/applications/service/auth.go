package service

import (
	"context"

	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/domains/auth"
)

var _ port.AuthService = (*authService)(nil)

type authService struct {
	repo port.AuthRepo
	jwt  *gojwt.JwtPublic
	pass *hexa.Password
}

func NewAuthService(repo port.AuthRepo, jwt *gojwt.JwtPublic, pass *hexa.Password) *authService {
	return &authService{repo, jwt, pass}
}

// Register implements [port.AuthService].
func (s *authService) Register(ctx context.Context, cmd port.Credentials) (port.Tokens, error) {
	email, err := auth.NormalizeEmail(cmd.Email)
	if err != nil {
		return port.Tokens{}, err
	}

	if err = auth.ValidateNewPassword(cmd.Password); err != nil {
		return port.Tokens{}, err
	}

	hashedPass, err := s.pass.Hash(ctx, cmd.Password)
	if err != nil {
		return port.Tokens{}, err
	}

	user, err := s.repo.CreateUser(ctx, email, hashedPass)
	if err != nil {
		return port.Tokens{}, nil
	}

	token, err := s.jwt.Generate(ctx, user.ID, nil, nil)
	if err != nil {
		return port.Tokens{}, nil
	}

	return port.Tokens{
		Access:     token.Access,
		AccessTtl:  token.AccessTtl,
		Refresh:    token.Refresh,
		RefreshTtl: token.RefreshTtl,
	}, nil
}

// Login implements [port.AuthService].
func (s *authService) Login(ctx context.Context, cmd port.Credentials) (port.Tokens, error) {
	email, err := auth.NormalizeEmail(cmd.Email)
	if err != nil {
		return port.Tokens{}, err
	}

	user, err := s.getUserToLogin(ctx, email)
	if err != nil {
		return port.Tokens{}, err
	}

	if err = s.verifyPassword(ctx, cmd.Password, user.HashedPassword); err != nil {
		return port.Tokens{}, err
	}

	token, err := s.jwt.Generate(ctx, user.ID, nil, nil)
	if err != nil {
		return port.Tokens{}, errors.Wrap(err)
	}

	return port.Tokens{
		Access:     token.Access,
		AccessTtl:  token.AccessTtl,
		Refresh:    token.Refresh,
		RefreshTtl: token.RefreshTtl,
	}, nil
}

// Refresh implements [port.AuthService].
func (s *authService) Refresh(ctx context.Context, cmd port.Refresh) (port.Tokens, error) {
	claims, err := s.validateRefresh(ctx, cmd.Token)
	if err != nil {
		return port.Tokens{}, err
	}

	user, err := s.getUserToRefreshToken(ctx, claims.Subject)
	if err != nil {
		return port.Tokens{}, err
	}

	token, err := s.jwt.Generate(ctx, user.ID, nil, nil)
	if err != nil {
		return port.Tokens{}, errors.Wrap(err)
	}

	return port.Tokens{
		Access:     token.Access,
		AccessTtl:  token.AccessTtl,
		Refresh:    token.Refresh,
		RefreshTtl: token.RefreshTtl,
	}, nil
}

// Me implements [port.AuthService].
func (s *authService) Me(ctx context.Context, cmd port.Me) (auth.User, error) {
	user, err := s.repo.UserByID(ctx, cmd.UserID)
	if err != nil {
		return auth.User{}, err
	}

	return auth.User{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) validateRefresh(ctx context.Context, token string) (*gojwt.JwtClaims, error) {
	claims, err := s.jwt.ValidateRefresh(ctx, token)
	if nil == err {
		return claims, nil
	}

	if errors.Is(err, gojwt.ErrInvalidToken) {
		return nil, errors.BadRequest(invalidToken)
	}

	return nil, errors.Wrap(err)
}

func (s *authService) getUserToRefreshToken(ctx context.Context, subject string) (auth.User, error) {
	user, err := s.repo.UserByID(ctx, subject)
	if nil == err {
		return user, nil
	}

	if errors.HasCode(err, errors.CodeNotFound) {
		return auth.User{}, errors.BadRequest(invalidToken)
	}

	return auth.User{}, errors.Wrap(err)
}

func (s *authService) getUserToLogin(ctx context.Context, email string) (auth.User, error) {
	user, err := s.repo.UserByEmail(ctx, email)
	if nil == err {
		return user, nil
	}

	if errors.HasCode(err, errors.CodeNotFound) {
		return auth.User{}, errors.Unauthorized(wrongEmailOrPassword)
	}

	return auth.User{}, err
}

func (s *authService) verifyPassword(ctx context.Context, plain, hashed string) error {
	ok, err := s.pass.Verify(ctx, plain, hashed)
	if nil == err && ok {
		return nil
	}

	if err != nil {
		return errors.Wrap(err)
	}

	return errors.Unauthorized(wrongEmailOrPassword)
}

const (
	wrongEmailOrPassword string = "wrong email or password"
	invalidToken         string = "invalid token"
)
