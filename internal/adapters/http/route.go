package http

import (
	"net/http"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa/hertz"
	"github.com/maadiii/payments/internal/adapters/http/dto"
	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/infrastructures/httpx"
	"github.com/maadiii/payments/internal/infrastructures/util"
)

const (
	walletV1Route = "/api/v1/wallets"
	authV1Route   = "/api/v1/auth"
)

func Wallet(h *server.Hertz, s port.WalletService, m *dto.WalletMapper) {
	h.Group(walletV1Route).
		Use(util.CheckUserIdHeader).
		GET("/:id", hertz.H(s.Get, m.Get, http.StatusOK)).
		GET("/:id/balances", hertz.H(s.Balance, m.Balance, http.StatusOK)).
		GET("/:id/entries", hertz.H(s.Entries, m.Entries, http.StatusOK)).
		POST("", hertz.H(s.OpenWallet, m.Open, http.StatusCreated)).
		POST("/:id/deposits", hertz.H(s.Deposit, m.Deposit, http.StatusOK)).
		POST("/:id/transfers", hertz.H(s.Transfer, m.Transfer, http.StatusOK))
}

func Auth(h *server.Hertz, s port.AuthService, m *dto.AuthMapper) {
	h.Group(authV1Route).
		POST("/register", hertz.H(s.Register, m.Register, http.StatusCreated)).
		POST("/login", hertz.H(s.Login, m.Login, http.StatusOK)).
		POST("/refresh", hertz.H(s.Refresh, m.Refresh, http.StatusOK)).
		Use(util.CheckUserIdHeader).
		GET("/me", hertz.H(s.Me, m.Me, http.StatusOK))
}

func Gateway(h *server.Hertz, jwt *gojwt.JwtPublic, cfg httpx.Config) {
	h.Any(
		walletV1Route+"/*path", util.Authorize(jwt),
		hertz.Forward(cfg.WalletServerTarget, cfg.WalletServerName, cfg.MaxConnWaitTime),
	)

	h.GET(
		authV1Route+"/me", util.Authorize(jwt),
		hertz.Forward(cfg.AuthServerTarget, cfg.AuthServerName, cfg.MaxConnWaitTime),
	)
	h.Any(
		authV1Route+"/*path", hertz.Forward(cfg.AuthServerTarget, cfg.AuthServerName, cfg.MaxConnWaitTime),
	)
}
