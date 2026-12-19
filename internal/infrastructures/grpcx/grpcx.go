package grpcx

import (
	"context"
	"fmt"
	"net"
	"strings"

	"buf.build/go/protovalidate"
	"github.com/bytedance/gopkg/util/logger"
	"github.com/maadiii/gojwt"
	"github.com/maadiii/hexa/errors"
	"github.com/maadiii/hexa/grpcx"
	walletv1 "github.com/maadiii/payments/internal/infrastructures/grpcx/pb/wallet/v1"
	"github.com/maadiii/payments/internal/infrastructures/util"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

func NewServer(
	logger *zap.Logger,
	cfg *Config,
	walletServer walletv1.WalletServiceServer,
	jwt *gojwt.JwtPublic,
) (*grpc.Server, error) {
	vd, err := protovalidate.New()
	if err != nil {
		return nil, errors.Wrap(err)
	}

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcx.RequestIDInterceptor,
			grpcx.AccessLogInterceptor(logger),
			errors.UnaryServerInterceptor(cfg.DevMod),
			grpcx.Recover,
			grpcx.ProtoValidatorInterceptor(vd),
			idempotentInterceptro,
			authenticateInterceptro(jwt),
		),
	)

	walletv1.RegisterWalletServiceServer(s, walletServer)

	return s, nil
}

func Serve(lc fx.Lifecycle, s *grpc.Server, cfg *Config) error {
	if cfg.DevMod {
		reflection.Register(s)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Port))
			if err != nil {
				return errors.Wrap(err)
			}

			go func() {
				if err := s.Serve(lis); err != nil {
					logger.Error("failed to start wallet grpc server", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			s.GracefulStop()

			return nil
		},
	})

	return nil
}

type Config struct {
	Port   string
	DevMod bool
}

func authenticateInterceptro(jwt *gojwt.JwtPublic) grpc.UnaryServerInterceptor {
	return func(
		c context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		values := metadata.ValueFromIncomingContext(c, "authorization")
		if len(values) != 1 || !strings.Contains(values[0], "Bearer") {
			return nil, errors.Unauthenticated("invalid authorization metadata")
		}
		_, token, found := strings.Cut(values[0], " ")
		if !found || token == "" {
			return nil, errors.Unauthenticated("invalid authorization metadata")
		}

		claims, err := jwt.ValidateAccess(c, token)
		if err != nil {
			return nil, errors.Unauthenticated("invalid token")
		}

		c = context.WithValue(c, util.UserIDCtxKey{}, claims.Subject)

		return handler(c, req)
	}
}

func idempotentInterceptro(
	c context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	if info.FullMethod != walletv1.WalletService_Transfer_FullMethodName {
		return handler(c, req)
	}

	md, _ := metadata.FromIncomingContext(c)
	k := first(md, mdIdempotencyKey)

	switch {
	case k == "":
		err = errors.ToGRPC(errors.WrapCK(
			nil, errors.CodeBadRequest, "required idempotency-key metadata",
		))
	case len(k) > maxIdemKeyLen:
		err = errors.ToGRPC(errors.WrapCK(
			nil, errors.CodeBadRequest, "invalid idempotency-key metadata",
		))
	}
	if err != nil {
		return
	}

	// TODO: add idempotency key to ctx
	return handler(c, req)
}

func first(md metadata.MD, key string) string {
	if v := md.Get(key); len(v) > 0 {
		return v[0]
	}

	return ""
}

const (
	mdRequestID      = "x-request-id"
	mdIdempotencyKey = "idempotency-key"
	maxRequestIDLen  = 64
	maxIdemKeyLen    = 255
)
