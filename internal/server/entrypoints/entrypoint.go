// Package entrypoints stores entrypoints to the CLI app.
package entrypoints

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/clearthree/gophkeeper/internal/grpc/proto"
	"github.com/clearthree/gophkeeper/internal/logger"
	"github.com/clearthree/gophkeeper/internal/server/config"
	"github.com/clearthree/gophkeeper/internal/server/interceptors"
	"github.com/clearthree/gophkeeper/internal/server/repositories"
	"github.com/clearthree/gophkeeper/internal/server/servers"
	"github.com/clearthree/gophkeeper/internal/server/services"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var pool *pgxpool.Pool
var topCtx = context.Background()

// Run initializes and starts the gRPC server
// It handles database connection, migrations, server setup, and graceful shutdown
func Run() error {
	logger.Log.Infof("starting server at :%d", config.Settings.GRPCPort)
	doneChan := make(chan struct{})
	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, syscall.SIGINT|syscall.SIGTERM|syscall.SIGQUIT)

	var err error
	pool, err = pgxpool.New(topCtx, config.Settings.DatabaseURI)
	if err != nil {
		return err
	}
	defer func(pool *pgxpool.Pool) {
		pool.Close()
	}(pool)

	ctx, cancel := context.WithTimeout(topCtx, 1*time.Second)
	defer cancel()

	if err = pool.Ping(ctx); err != nil {
		return err
	}
	err = migrateDB(pool)
	if err != nil {
		return err
	}

	userService := services.NewUserService(repositories.NewUserRepository(pool), doneChan)
	contentService := services.NewContentService(repositories.NewContentRepository(pool), doneChan)

	authServer := servers.NewAuthServer(userService)
	contentServer := servers.NewContentServer(contentService)

	tlsConfig, err := prepareCerts()
	if err != nil {
		return err
	}
	creds := credentials.NewTLS(tlsConfig)

	gRPCServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(interceptors.BearerAuthUnaryInterceptor(), logging.UnaryServerInterceptor(logger.InterceptorLogger(logger.Log))),
		grpc.ChainStreamInterceptor(interceptors.BearerAuthStreamInterceptor(), logging.StreamServerInterceptor(logger.InterceptorLogger(logger.Log))),
		grpc.Creds(creds),
	)
	go func() {
		<-sigint
		logger.Log.Info("shutting down GRPC server")
		gRPCServer.GracefulStop()
		close(doneChan)
	}()

	listen, err := net.Listen("tcp", ":"+strconv.Itoa(config.Settings.GRPCPort))
	if err != nil {
		logger.Log.Fatal(err)
	}

	proto.RegisterGophKeeperServiceServer(gRPCServer, contentServer)
	proto.RegisterGophKeeperAuthServiceServer(gRPCServer, authServer)
	logger.Log.Info("gRPC server listening on", listen.Addr())
	if err = gRPCServer.Serve(listen); err != nil {
		log.Fatal(err)
	}
	logger.Log.Info("Server initiation completed, starting to serve")

	<-doneChan
	if pool != nil {
		logger.Log.Info("shutting down db pool")
		pool.Close()
	}
	logger.Log.Info("Bye")
	return nil
}

func migrateDB(pool *pgxpool.Pool) error {
	dbPool := stdlib.OpenDBFromPool(pool)
	return goose.Up(dbPool, "internal/server/migrations")
}

func prepareCerts() (*tls.Config, error) {
	pemServerCA, err := os.ReadFile("cert/ca-cert.pem")
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemServerCA) {
		return nil, fmt.Errorf("failed to add server CA's certificate")
	}

	serverCert, err := tls.LoadX509KeyPair(config.Settings.CertPath, config.Settings.KeyPath)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    certPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
	}, nil
}
