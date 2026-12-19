package main

import (
	"context"
	"os"

	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/hexa/logging"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func main() {
	fx.New(
		fx.Provide(context.Background),
		provideConfig(),
		provideLogger(),
		provideJwtPublic(),
	).Run()
}

func provideLogger() fx.Option {
	return fx.Options(
		// provide wallet logger
		fx.Provide(
			fx.Annotate(
				func(lc fx.Lifecycle, opts logging.Options) *zap.Logger {
					logger, closeFn := logging.New(os.Stdout, opts)

					lc.Append(fx.Hook{
						OnStop: func(ctx context.Context) error {
							closeFn()

							return nil
						},
					})

					return logger
				},
				fx.ParamTags(``, walletLoggerOptions),
				fx.ResultTags(walletLogger),
			),
			// provide auth logger
			fx.Annotate(
				func(lc fx.Lifecycle, opts logging.Options) *zap.Logger {
					logger, closeFn := logging.New(os.Stdout, opts)

					lc.Append(fx.Hook{
						OnStop: func(ctx context.Context) error {
							closeFn()

							return nil
						},
					})

					return logger
				},
				fx.ParamTags(``, authLoggerOptions),
				fx.ResultTags(authLogger),
			),
			// provide self logger, log the self modular monolith server
			fx.Annotate(
				func(lc fx.Lifecycle, envMod string) *zap.Logger {
					logger, closeFn := logging.New(os.Stdout, logging.Options{
						Service: "payment-" + envMod,
						Version: "0.0.1",
					})

					lc.Append(fx.Hook{
						OnStop: func(ctx context.Context) error {
							closeFn()

							return nil
						},
					})

					return logger
				},
				fx.ParamTags(``, devModEnv),
				fx.ResultTags(selfLogger),
			),
		),

		// provide fx self logger
		fx.WithLogger(
			func(p loggerParams) fxevent.Logger {
				envMod := os.Getenv("ENV")
				if devMod(envMod) {
					return &fxevent.ConsoleLogger{W: os.Stdout}
				}

				return &fxevent.ZapLogger{Logger: p.Log}
			},
		),
	)
}

func provideJwtPublic() fx.Option {
	return fx.Provide(
		func(cfg *gojwt.PublicConfig) (*gojwt.JwtPublic, error) {
			jwt, err := gojwt.NewPublicSig(cfg)
			if nil == err {
				return jwt, err
			}

			return nil, errors.Wrap(err)
		},
	)
}

const (
	walletLogger = `name:"walletLogger"`
	authLogger   = `name:"authLogger"`
	selfLogger   = `name:"selfLogger"`
)

type loggerParams struct {
	fx.In
	Log *zap.Logger `name:"selfLogger"`
}
