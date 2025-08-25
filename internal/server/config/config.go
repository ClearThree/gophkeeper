// Package config contains settings for the client app.
package config

import (
	"errors"
	"flag"
	"io"
	"os"
)

// Config represents the application configuration settings
// It contains all necessary parameters for application initialization
type Config struct {
	// LogLevel specifies the logging level for the application
	// Default value is set to "INFO"
	LogLevel string `env:"LOG_LEVEL" envDefault:"INFO"`

	// DatabaseURI holds the connection string for the database
	DatabaseURI string `env:"DATABASE_URI"`

	// SecretKey is used for various cryptographic operations
	// Default value is a placeholder and should be replaced in production
	SecretKey string `env:"SECRET_KEY" envDefault:"DontUseThatInProduction"`

	// KeyPath specifies the file path to the private key for TLS
	KeyPath string `env:"KEY_PATH" envDefault:"./cert/server-key.pem"`

	// CertPath specifies the file path to the certificate for TLS
	CertPath string `env:"CERT_PATH" envDefault:"./cert/server-cert.pem"`

	// DatabaseMaxConnections defines the maximum number of open database connections
	DatabaseMaxConnections int `env:"DATABASE_MAX_CONNECTIONS" envDefault:"99"`

	// BufferSize defines the size of the buffer used for data operations
	BufferSize int `env:"BUFFER_SIZE" envDefault:"1048576"`

	// GRPCPort specifies the port for gRPC server
	GRPCPort int `env:"GRPC_PORT" envDefault:"9000"`

	// JWTExpireHours defines the expiration time for JWT tokens in hours
	JWTExpireHours int64 `env:"JWT_EXPIRE_HOURS" envDefault:"96"`
}

// Settings is a global variable holding the application configuration
var Settings Config

// NewConfigFromArgs creates a new Config instance from command-line arguments
// It initializes the configuration based on provided arguments
func NewConfigFromArgs(argsConfig ArgsConfig) Config {
	return Config{
		DatabaseURI: argsConfig.DatabaseURI.String(),
	}
}

// Sanitize validates and normalizes configuration settings
// It checks the certificate and key files for validity
func (cfg *Config) Sanitize() {
	_, _, err := GetCertAndKey()
	if err != nil {
		os.Exit(1)
	}
}

// ArgsConfig represents command-line arguments configuration
type ArgsConfig struct {
	DatabaseURI DatabaseURI
}

var argsConfig ArgsConfig

// DatabaseURI represents the database connection string configuration
type DatabaseURI struct {
	DSN string
}

// String returns the database connection string
func (d *DatabaseURI) String() string {
	return d.DSN
}

// Set parses and validates the database connection string from command-line
// Returns an error if the DSN is empty
func (d *DatabaseURI) Set(flagValue string) error {
	if flagValue == "" {
		return errors.New("database DSN must not be empty")
	}
	d.DSN = flagValue
	return nil
}

// ParseFlags parses command-line flags and initializes configuration settings
// It sets up the database URI and populates the global Settings variable
func ParseFlags() {
	databaseURI := new(DatabaseURI)
	flag.Var(databaseURI, "d", "DSN to connect to the database")
	flag.Parse()

	argsConfig.DatabaseURI = *databaseURI
	Settings = NewConfigFromArgs(argsConfig)
}

func closeWrapper(file *os.File) {
	closeErr := file.Close()
	if closeErr != nil {
		return
	}
}

// GetCertAndKey reads the TLS certificate and private key files
// Returns the certificate and key bytes along with any errors encountered
func GetCertAndKey() ([]byte, []byte, error) {
	certFile, err := os.OpenFile(Settings.CertPath, os.O_RDWR, 0644)
	defer closeWrapper(certFile)
	if err != nil {
		return nil, nil, err
	}
	keyFile, err := os.OpenFile(Settings.KeyPath, os.O_RDWR, 0644)
	defer closeWrapper(keyFile)
	if err != nil {
		return nil, nil, err
	}
	var certBytes, keyBytes []byte
	certBytes, err = io.ReadAll(certFile)
	if err != nil {
		return nil, nil, err
	}
	keyBytes, err = io.ReadAll(keyFile)
	if err != nil {
		return nil, nil, err
	}

	return certBytes, keyBytes, nil
}

func init() {
	Settings.LogLevel = "INFO"
	Settings.DatabaseURI = ""
	Settings.SecretKey = "DontUseThatInProduction" // Ожидается, что настоящий ключ будет передан через env
	Settings.KeyPath = "./key.pem"
	Settings.CertPath = "./cert.pem"
}
