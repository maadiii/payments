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
				mod := cfg.String("ENV")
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
				port := env.String("HTTP_PORT")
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
				port := env.String("GRPC_PORT")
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
		// wallet database DSN provider
		fx.Annotate(
			func(cfg *hexa.Env) (string, error) {
				dsn := cfg.String("WALLET_PG_DSN")
				if nil == cfg.Err() {
					return dsn, nil
				}

				return "", cfg.Err()
			}, fx.ResultTags(walletDbDsn),
		),
		// auth database DSN provider
		fx.Annotate(
			func(cfg *hexa.Env) (string, error) {
				dsn := cfg.String("AUTH_PG_DSN")
				if nil == cfg.Err() {
					return dsn, nil
				}

				return "", cfg.Err()
			}, fx.ResultTags(authDbDsn),
		),
	)
}

func provideLoggerConfig() fx.Option {
	return fx.Options(
		// provide wallet service logging options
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
				fx.ResultTags(walletLoggerOptions),
				fx.ParamTags(``, devModEnv),
			),
		),
		// provide auth service logging options
		fx.Provide(
			fx.Annotate(
				func(env *hexa.Env, envMod string) (logging.Options, error) {
					serviceName := env.String("AUTH_SERVICE_NAME")
					version := env.String("AUTH_VERSION")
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
				fx.ResultTags(authLoggerOptions),
				fx.ParamTags(``, devModEnv),
			),
		),
	)
}

func provideJwtConfig() fx.Option {
	return fx.Provide(
		// jwt public config
		fx.Annotate(
			func(env *hexa.Env, envMod string) (*gojwt.PublicConfig, error) {
				accPrivateKeyPath := env.String("JWT_ACCESS_PRIVATE_KEY_PATH")
				accPublicKeyPath := env.String("JWT_ACCESS_PUBLIC_KEY_PATH")
				refPrivateKeyPath := env.String("JWT_REFRESH_PRIVATE_KEY_PATH")
				refPublicKeyPath := env.String("JWT_REFRESH_PUBLIC_KEY_PATH")
				attl := env.Duration("JWT_ACCESS_TTL")
				rttl := env.Duration("JWT_REFRESH_TTL")
				audience := env.String("JWT_AUDIENCE")

				if err := env.Err(); err != nil {
					return nil, errors.Wrap(err)
				}

				if devMod(envMod) {
					attl = 24 * time.Hour //nolint
				}

				return &gojwt.PublicConfig{
					Issuer:               "payments",
					Audience:             strings.Split(audience, ","),
					AccessPrivateKeyPath: accPrivateKeyPath,
					AccessPublicKeyPath:  accPublicKeyPath,
					RefreshPrivatePath:   refPrivateKeyPath,
					RefreshPublicKeyPath: refPublicKeyPath,
					AccessTtl:            attl,
					RefreshTtl:           rttl,
				}, nil
			},
			fx.ParamTags(``, devModEnv),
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
	devModEnv           = `name:"devModEnv"`
	walletDbDsn         = `name:"walletDbDSN"`
	walletLoggerOptions = `name:"walletLoggerOptions"`
	authDbDsn           = `name:"authDbDsn"`
	authLoggerOptions   = `name:"authLoggerOptions"`

	maxConnWaitTime     = 5 * time.Second
	maxReadTimeout      = 10 * time.Second
	maxWriteTimeout     = 10 * time.Second
	maxIdleTimeout      = 30 * time.Second
	maxRequestBodyBytes = 4 << 20
	maxKeepBodyBytes    = 4 << 20
	maxHeaderBytes      = 1 << 20
)
