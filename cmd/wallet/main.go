package main

import (
	"context"
	"os"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa"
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
		provideRepo(),
		provideJwtPublic(),
		provideMapper(),
		provideService(),
		provideServer(),
	).Run()
}

func provideLogger() fx.Option {
	return fx.Options(
		fx.Provide(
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
		),

		fx.WithLogger(
			func(logger *zap.Logger) fxevent.Logger {
				envMod := os.Getenv("WALLET_ENV")
				if devMod(envMod) {
					return &fxevent.ConsoleLogger{W: os.Stdout}
				}

				return &fxevent.ZapLogger{Logger: logger}
			},
		),
	)
}

func provideRepo() fx.Option {
	return fx.Provide(
		fx.Annotate(
			persistency.NewPgxPool,
			fx.ParamTags(``, ``, walletDbDsn),
		),

		func(pool *pgxpool.Pool) hexa.DBTX {
			return hexa.CtxDB{Pool: pool}
		},

		func(pool *pgxpool.Pool) hexa.Transactor {
			return hexa.NewPgxTx(
				pool, hexa.WithMaxRetries(5), //nolint
			)
		},

		fx.Annotate(
			hexa.NewIdempotencyStore,
			fx.As(new(hexa.IdempotencyStore)),
		),

		fx.Annotate(
			repo.NewWalletRepo,
			fx.As(new(port.WalletRepo)),
		),
	)
}

func provideJwtPublic() fx.Option {
	return fx.Provide(
		func(cfg *gojwt.PublicConfig) (*gojwt.JwtPublic, error) {
			jwt, err := gojwt.NewPublicVer(cfg)
			if nil == err {
				return jwt, err
			}

			return nil, errors.Wrap(err)
		},
	)
}

func provideMapper() fx.Option {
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
		dto.NewWalletMapper,
	)
}

func provideService() fx.Option {
	return fx.Provide(
		func() (service.IDGeneratorFn, service.ClockFn) {
			return func() string { return uuid.NewV7().String() }, time.Now
		},

		fx.Annotate(
			service.NewWalletService,
			fx.As(new(port.WalletService)),
		),
	)
}

func provideServer() fx.Option {
	return fx.Options(
		fx.Provide(httpx.NewServer),
		fx.Invoke(httpx.Health),
		fx.Invoke(http.Wallet),
	)
}
