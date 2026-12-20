package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/hexa/logging"
	"github.com/maadiii/payments/internal/infrastructures/grpcx"
	"github.com/maadiii/payments/internal/infrastructures/httpx"
	"go.uber.org/fx"
	"go.uber.org/zap/zapcore"
)

func provideConfig() fx.Option {
	return fx.Options(
		provideEnvModConfig(),
		provideHttpxConfig(),
		provideDbDsnConfig(),
		provideGrpcxConfig(),
		provideJwtConfig(),
		provideLoggerConfig(),
	)
}

func provideEnvModConfig() fx.Option {
	return fx.Provide(
		// environment variable provider
		func() *hexa.Env {
			return hexa.NewEnv(os.LookupEnv)
		},

		// environment mode provider -> development, stage, production
		fx.Annotate(
			func(cfg *hexa.Env) (string, error) {
				mod := cfg.String("WALLET_ENV")
				if nil == cfg.Err() {
					return mod, nil
				}

				return "", cfg.Err()
			},
			fx.ResultTags(devModEnv),
		),
	)
}

func provideHttpxConfig() fx.Option {
	return fx.Provide(
		fx.Annotate(
			func(env *hexa.Env, envMod string) (*httpx.Config, error) {
				port := env.String("WALLET_HTTP_PORT")
				if env.Err() != nil {
					return nil, env.Err()
				}

				return &httpx.Config{
					DevMod: devMod(envMod),
					Port:   port,

					MaxConnWaitTime:     maxConnWaitTime,
					MaxReadTimeout:      maxReadTimeout,
					MaxWriteTimeout:     maxWriteTimeout,
					MaxIdleTimeout:      maxIdleTimeout,
					MaxRequestBodyBytes: maxRequestBodyBytes,
					MaxKeepBodyBytes:    maxKeepBodyBytes,
					MaxHeaderBytes:      maxHeaderBytes,
				}, nil
			}, fx.ParamTags(``, devModEnv),
		),
	)
}

func provideGrpcxConfig() fx.Option {
	return fx.Provide(
		// grpc server config
		fx.Annotate(
			func(env *hexa.Env, envMod string) (*grpcx.Config, error) {
				port := env.String("WALLET_GRPC_PORT")
				if err := env.Err(); err != nil {
					return nil, errors.Wrap(err)
				}

				return &grpcx.Config{
					Port:   port,
					DevMod: devMod(envMod),
				}, nil
			},
			fx.ParamTags(``, devModEnv),
		),
	)
}

func provideDbDsnConfig() fx.Option {
	return fx.Provide(
		fx.Annotate(
			func(cfg *hexa.Env) (string, error) {
				dsn := cfg.String("WALLET_PG_DSN")
				if nil == cfg.Err() {
					return dsn, nil
				}

				return "", cfg.Err()
			}, fx.ResultTags(walletDbDsn),
		),
	)
}

func provideJwtConfig() fx.Option {
	return fx.Provide(
		func(env *hexa.Env) (*gojwt.PublicConfig, error) {
			path := env.String("JWT_ACCESS_PUBLIC_KEY_PATH")
			issuer := env.String("JWT_ISSUER")
			audience := env.String("JWT_AUDIENCE")
			if err := env.Err(); err != nil {
				return nil, err
			}

			return &gojwt.PublicConfig{
				Issuer:               issuer,
				Audience:             strings.Split(audience, ","),
				AccessPublicKeyPath:  path,
				RefreshPublicKeyPath: path,
			}, nil
		},
	)
}

func provideLoggerConfig() fx.Option {
	return fx.Options(
		fx.Provide(
			fx.Annotate(
				func(env *hexa.Env, envMod string) (logging.Options, error) {
					serviceName := env.String("WALLET_SERVICE_NAME")
					version := env.String("WALLET_VERSION")
					opt := logging.Options{}
					if err := env.Err(); err != nil {
						return opt, err
					}

					opt.Service = fmt.Sprintf("%s-%s", serviceName, envMod)
					opt.Version = fmt.Sprintf("%s-%s", version, envMod)
					opt.Level = zapcore.DebugLevel
					opt.Format = "text"
					if !devMod(envMod) {
						opt.Level = zapcore.InfoLevel
						opt.Format = "json"
					}

					return opt, nil
				},
				fx.ParamTags(``, devModEnv),
			),
		),
	)
}

func devMod(envMod string) bool {
	if envMod != "production" && envMod != "stage" {
		return true
	}

	return false
}

const (
	devModEnv   = `name:"devModEnv"`
	walletDbDsn = `name:"walletDbDSN"`

	maxConnWaitTime     = 5 * time.Second
	maxReadTimeout      = 10 * time.Second
	maxWriteTimeout     = 10 * time.Second
	maxIdleTimeout      = 30 * time.Second
	maxRequestBodyBytes = 4 << 20
	maxKeepBodyBytes    = 4 << 20
	maxHeaderBytes      = 1 << 20
)
