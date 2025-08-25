// Package entrypoints stores entrypoints to the CLI app.
package entrypoints

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strconv"

	"github.com/clearthree/gophkeeper/internal/client/config"
	handlers2 "github.com/clearthree/gophkeeper/internal/client/handlers"
	"github.com/clearthree/gophkeeper/internal/client/repositories"
	"github.com/clearthree/gophkeeper/internal/client/services"
	pb "github.com/clearthree/gophkeeper/internal/grpc/proto"
	"github.com/clearthree/gophkeeper/internal/logger"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var conn *grpc.ClientConn

// RootCmd represents the root command for the Gophkeeper application
// Contains the main description and core commands for the application
var rootCmd = &cobra.Command{
	Use:  "Gophkeeper",
	Long: `Your passwords, cards, files and texts keeper.`,
}

// Run initializes and starts the application
// Sets up TLS certificates, connects to gRPC server
// and registers all commands in the root command interface
func Run() *cobra.Command {
	tlsConfig, err := prepareCerts()
	if err != nil {
		logger.Log.Fatalf("Error preparing certs %f", err)
	}

	addr := config.Settings.GRPCHost + ":" + strconv.Itoa(config.Settings.GRPCPort)
	logger.Log.Infof("Connecting to %s", addr)
	conn, err = grpc.NewClient(
		config.Settings.GRPCHost+":"+strconv.Itoa(config.Settings.GRPCPort),
		grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig)),
		grpc.WithUnaryInterceptor(logging.UnaryClientInterceptor(logger.InterceptorLogger(logger.Log))),
		grpc.WithStreamInterceptor(logging.StreamClientInterceptor(logger.InterceptorLogger(logger.Log))),
	)
	if err != nil {
		logger.Log.Fatal(err)
	}

	// Creating gRPC clients
	authClient := pb.NewGophKeeperAuthServiceClient(conn)
	contentClient := pb.NewGophKeeperServiceClient(conn)

	// Initializing repository and service
	gophkeeperRepository := repositories.NewGophKeeperRPCRepository(authClient, contentClient)
	gophkeeperService := services.NewGophKeeperService(gophkeeperRepository)

	// Creating handlers
	userHandler := handlers2.NewUserHandler(gophkeeperService)
	contentHandler := handlers2.NewContentHandler(gophkeeperService)

	// Registering commands in the root command interface
	rootCmd.AddCommand(userHandler.AuthenticateCommand())
	rootCmd.AddCommand(userHandler.RegisterCommand())
	rootCmd.AddCommand(contentHandler.GetContentMetaCommand())
	rootCmd.AddCommand(contentHandler.GetContentCommand())
	rootCmd.AddCommand(contentHandler.CreateBinaryCommand())
	rootCmd.AddCommand(contentHandler.CreateTextCommand())
	rootCmd.AddCommand(contentHandler.CreateLoginPassCommand())
	rootCmd.AddCommand(contentHandler.CreateBankCardCommand())
	rootCmd.AddCommand(contentHandler.UpdateCommand())
	rootCmd.AddCommand(contentHandler.DeleteCommand())

	return rootCmd
}

// Close properly closes the gRPC connection
func Close() {
	err := conn.Close()
	if err != nil {
		logger.Log.Fatal(err)
	}
}

func prepareCerts() (*tls.Config, error) {
	pemClientCA, err := os.ReadFile("cert/ca-cert.pem")
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemClientCA) {
		return nil, fmt.Errorf("failed to add client CA's certificate")
	}

	clientCert, err := tls.LoadX509KeyPair(config.Settings.CertPath, config.Settings.KeyPath)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      certPool,
	}, nil
}
