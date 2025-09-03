package handlers

import (
	"log"

	"github.com/clearthree/gophkeeper/internal/client/services"
	"github.com/spf13/cobra"
)

// IUserHandler defines the interface for user-related operations
// Provides methods for user authentication and registration
type IUserHandler interface {
	// AuthenticateCommand creates a cobra command for user authentication
	// Allows users to log in using their credentials
	// Requires 'login' and 'password' flags to be provided
	// Returns a *cobra.Command instance for authentication
	AuthenticateCommand() *cobra.Command

	// RegisterCommand creates a cobra command for user registration
	// Allows new users to create an account
	// Requires 'login' and 'password' flags to be provided
	// Returns a *cobra.Command instance for registration
	RegisterCommand() *cobra.Command
}

// UserHandler is a struct that implements IUserHandler interface
// Manages user operations through the provided service
type UserHandler struct {
	service services.IGophKeeperService
}

// NewUserHandler creates a new instance of UserHandler
// Initializes the handler with the provided service
func NewUserHandler(service services.IGophKeeperService) *UserHandler {
	return &UserHandler{service: service}
}

// AuthenticateCommand creates a cobra command for user authentication
// Allows users to log in using their credentials
func (u UserHandler) AuthenticateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "authenticate",
		Short: "Authenticates user",
		Run:   u.service.Authenticate,
	}

	cmd.Flags().StringP("login", "l", "", "login")
	cmd.Flags().StringP("password", "p", "", "password")
	if err := cmd.MarkFlagRequired("login"); err != nil {
		log.Fatal(err)
	}
	if err := cmd.MarkFlagRequired("password"); err != nil {
		log.Fatal(err)
	}

	return cmd
}

// RegisterCommand creates a cobra command for user registration
// Allows new users to create an account
func (u UserHandler) RegisterCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Registers new user",
		Run:   u.service.Register,
	}

	cmd.Flags().StringP("login", "l", "", "login")
	cmd.Flags().StringP("password", "p", "", "password")
	if err := cmd.MarkFlagRequired("login"); err != nil {
		log.Fatal(err)
	}
	if err := cmd.MarkFlagRequired("password"); err != nil {
		log.Fatal(err)
	}
	return cmd
}
