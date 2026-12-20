package main

import (
	"context"
	"os"

	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/hexa/logging"
	"github.com/maadiii/payments/internal/adapters/http"
	"github.com/maadiii/payments/internal/adapters/http/dto"
	"github.com/maadiii/payments/internal/adapters/http/dto/mapper"
	"github.com/maadiii/payments/internal/adapters/repo"
	"github.com/maadiii/payments/internal/applications/port"
	"github.com/maadiii/payments/internal/applications/service"
	"github.com/maadiii/payments/internal/infrastructures/httpx"
	"github.com/maadiii/payments/internal/infrastructures/persistency"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func main() {
	fx.New(
		fx.Provide(context.Background),
		provideConfig(),
		provideLogger(),
		provideRepos(),
		provideJwtPublic(),
		provideDtoMapper(),
		provideServices(),
		provideServer(),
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

func provideRepos() fx.Option {
	return fx.Provide(
		// provide wallet DB
		fx.Annotate(
			persistency.NewPgxPool,
			fx.ParamTags(``, ``, walletDbDsn),
			fx.ResultTags(walletDb),
		),

		// provide auth DB
		fx.Annotate(
			persistency.NewPgxPool,
			fx.ParamTags(``, ``, authDbDsn),
			fx.ResultTags(authDb),
		),

		// provide wallet repo
		fx.Annotate(
			repo.NewWalletRepo,
			fx.ParamTags(walletDb),
		),

		// provide auth repo
		fx.Annotate(
			repo.NewAuthRepo,
			fx.ParamTags(authDb),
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

func provideDtoMapper() fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() *mapper.OpenWallet { return new(mapper.OpenWallet) },
			fx.As(new(dto.MapperOpen)),
		),
		fx.Annotate(
			func() *mapper.GetWallet { return new(mapper.GetWallet) },
			fx.As(new(dto.MapperGet)),
		),
		fx.Annotate(
			func() *mapper.Entries { return new(mapper.Entries) },
			fx.As(new(dto.MapperEntries)),
		),
		fx.Annotate(
			func() *mapper.Deposit { return new(mapper.Deposit) },
			fx.As(new(dto.MapperDeposit)),
		),
		fx.Annotate(
			func() *mapper.Balance { return new(mapper.Balance) },
			fx.As(new(dto.MapperBalance)),
		),
		fx.Annotate(
			func() *mapper.Transfer { return new(mapper.Transfer) },
			fx.As(new(dto.MapperTransfer)),
		),

		fx.Annotate(
			func() *mapper.Register { return new(mapper.Register) },
			fx.As(new(dto.MapperRegister)),
		),
		fx.Annotate(
			func() *mapper.Login { return new(mapper.Login) },
			fx.As(new(dto.MapperLogin)),
		),
		fx.Annotate(
			func() *mapper.Refresh { return new(mapper.Refresh) },
			fx.As(new(dto.MapperRefresh)),
		),
		fx.Annotate(
			func() *mapper.Me { return new(mapper.Me) },
			fx.As(new(dto.MapperMe)),
		),

		dto.NewAuthMapper,
		dto.NewWalletMapper,
	)
}

func provideServices() fx.Option {
	return fx.Provide(
		fx.Annotate(
			service.NewWalletService,
			fx.As(new(port.WalletService)),
		),
		fx.Annotate(
			service.NewAuthService,
			fx.As(new(port.AuthService)),
		),
	)
}

func provideServer() fx.Option {
	return fx.Options(
		fx.Provide(httpx.NewServer),
		fx.Invoke(httpx.Health),
		fx.Invoke(http.Wallet),
		fx.Invoke(http.Auth),
	)
}

const (
	walletDb     = `name:"walletDb"`
	walletLogger = `name:"walletLogger"`

	authLogger = `name:"authLogger"`
	authDb     = `name:"authDb"`

	selfLogger = `name:"selfLogger"`
)

type loggerParams struct {
	fx.In
	Log *zap.Logger `name:"selfLogger"`
}
