// Package config contains settings for the client app.
package config

// Config represents the configuration structure for the application
// containing main settings and parameters
type Config struct {
	// LogLevel defines the logging level for the application
	// Possible values: DEBUG, INFO, WARN, ERROR
	// Default value: "INFO"
	LogLevel string `env:"LOG_LEVEL" envDefault:"INFO"`

	// KeyPath specifies the path to the private key file
	// Used for SSL connection
	// Default value: "./cert/client-key.pem"
	KeyPath string `env:"KEY_PATH" envDefault:"./cert/client-key.pem"`

	// CertPath specifies the path to the certificate file
	// Used for SSL connection
	// Default value: "./cert/client-cert.pem"
	CertPath string `env:"CERT_PATH" envDefault:"./cert/client-cert.pem"`

	// GRPCHost defines the host for gRPC server connection
	// Can be an IP address or domain name
	// Default value: "localhost"
	GRPCHost string `env:"GRPC_HOST" envDefault:"localhost"`

	// TokenFile specifies the path to the authorization token file
	// Default value: "./token"
	TokenFile string `env:"TOKEN_FILE" envDefault:"./token"`

	// BufferSize defines the maximum buffer size for data processing
	// Value is specified in bytes
	// Default value: 1048576 (1 MB)
	BufferSize int `env:"BUFFER_SIZE" envDefault:"1048576"`

	// GRPCPort defines the port for gRPC server connection
	// Default value: 9000
	GRPCPort int `env:"GRPC_PORT" envDefault:"9000"`
}

// Settings is a global variable containing current
var Settings Config
