package grpc_server

import (
	"context"
	"fmt"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"log/slog"
	"movies-s3client.paarkz/internal/config"
	grpcDelivery "movies-s3client.paarkz/internal/delivery/grpc"
	"movies-s3client.paarkz/internal/services"
	"net"
)

type GRPCServer struct {
	grpcServer *grpc.Server
	port       int
}

func New(cfg *config.Config, log *slog.Logger, services *services.Services) *GRPCServer {
	loggingOpts := []logging.Option{
		logging.WithLogOnEvents(
			logging.PayloadReceived, logging.PayloadSent,
		),
	}

	recoveryOpts := []recovery.Option{
		recovery.WithRecoveryHandler(func(p interface{}) (err error) {
			log.Error("Recovered from panic", slog.Any("panic", p))

			return status.Errorf(codes.Internal, "internal error")
		}),
	}

	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(
		recovery.UnaryServerInterceptor(recoveryOpts...),
		logging.UnaryServerInterceptor(interceptorLogger(log), loggingOpts...),
	))

	grpcDelivery.Register(grpcServer, services)
	reflection.Register(grpcServer)

	return &GRPCServer{grpcServer: grpcServer, port: cfg.GRPCPort}
}

func (s *GRPCServer) Run() error {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return err
	}

	if err := s.grpcServer.Serve(l); err != nil {
		return err
	}

	return nil
}

func (s *GRPCServer) Stop() {
	s.grpcServer.GracefulStop()
}

func interceptorLogger(l *slog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		l.Log(ctx, slog.Level(lvl), msg, fields...)
	})
}
