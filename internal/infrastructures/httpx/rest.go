package httpx

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"unicode"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/go-playground/validator/v10"
	"github.com/hertz-contrib/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/hexa/hertz"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func NewServer(lc fx.Lifecycle, logger *zap.Logger, cfg *Config) (*server.Hertz, error) {
	// hlog.SetLevel(hlog.LevelFatal)

	vd, err := NewValidator()
	if err != nil {
		return nil, err
	}

	s := server.New(
		hertz.SetValidator(vd),
		server.WithHostPorts(fmt.Sprintf(":%s", cfg.Port)),
		server.WithMaxRequestBodySize(cfg.MaxRequestBodyBytes),
		server.WithMaxKeepBodySize(cfg.MaxKeepBodyBytes),
		server.WithMaxHeaderBytes(cfg.MaxHeaderBytes),
		server.WithReadTimeout(cfg.MaxReadTimeout),
		server.WithWriteTimeout(cfg.MaxWriteTimeout),
		server.WithIdleTimeout(cfg.MaxIdleTimeout),
	)

	middlewares(s, logger, cfg)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := s.Run(); err != nil {
					logger.Error("failed to run the server", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			err := s.Shutdown(ctx)
			if err != nil {
				logger.Error("failed to shutdown the server", zap.Error(err))
			}

			return err
		},
	})

	return s, nil
}

func Health(h *server.Hertz, pool *pgxpool.Pool) {
	h.GET("/healthz", func(_ context.Context, rc *app.RequestContext) {
		rc.Status(http.StatusOK)
	})

	h.GET("/readyz", func(c context.Context, rc *app.RequestContext) {
		c, cancel := context.WithTimeout(c, 5*time.Second) //nolint
		defer cancel()

		if err := pool.Ping(c); err != nil {
			_ = rc.AbortWithError(http.StatusServiceUnavailable, err)

			return
		}

		rc.Status(http.StatusOK)
	})
}

func NewValidator() (*validator.Validate, error) {
	v := validator.New()

	if err := v.RegisterValidation("password", validatePassword); err != nil {
		return nil, errors.Wrap(err)
	}

	return v, nil
}

func middlewares(s *server.Hertz, logger *zap.Logger, cfg *Config) {
	s.Use(hertz.SimpleRequestId)
	// TODO: get user id from context to authenticate
	s.Use(hertz.AccessLog(logger, func(ctx context.Context) string { return "" }))
	s.Use(errors.ErrorHandler(cfg.DevMod))
	s.Use(hertz.Recover)

	if len(cfg.CORS) > 0 {
		s.Use(handleCors(cfg))
	}

	hertz.NoRouteAndNoMethod(s)
}

type Config struct {
	DevMod        bool
	Port          string
	CORS          []string
	AllowMethods  []string
	AllowHeaders  []string
	ExposeHeaders []string

	MaxConnWaitTime     time.Duration
	MaxReadTimeout      time.Duration
	MaxWriteTimeout     time.Duration
	MaxIdleTimeout      time.Duration
	MaxRequestBodyBytes int
	MaxHeaderBytes      int
	MaxKeepBodyBytes    int

	WalletServerName   string
	WalletServerTarget string

	AuthServerName   string
	AuthServerTarget string
}

func handleCors(cfg *Config) app.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     cfg.CORS,
		AllowMethods:     cfg.AllowMethods,
		AllowHeaders:     cfg.AllowHeaders,
		ExposeHeaders:    cfg.ExposeHeaders,
		AllowCredentials: true,
		MaxAge:           12 * time.Hour, //nolint:mnd
	})
}

func validatePassword(fl validator.FieldLevel) bool {
	var hasUpper, hasLower, hasDigit, hasSpecial bool

	for _, r := range fl.Field().String() {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasDigit && hasSpecial
}
