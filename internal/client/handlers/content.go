// Package handlers stores all the business-logic handlers for CLI app.
package handlers

import (
	"log"

	"github.com/clearthree/gophkeeper/internal/client/services"
	"github.com/spf13/cobra"
)

// IContentHandler defines the interface for content handling operations
// Provides methods for managing different types of content
type IContentHandler interface {
	// GetContentMetaCommand creates a cobra command for retrieving content metadata
	// Allows users to view stored data metadata
	// Returns a *cobra.Command instance
	GetContentMetaCommand() *cobra.Command

	// GetContentCommand creates a cobra command for retrieving content by ID
	// Allows users to fetch specific content using its ID
	// Requires the 'id' flag to be provided
	// Returns a *cobra.Command instance
	GetContentCommand() *cobra.Command

	// CreateTextCommand creates a cobra command for adding text content
	// Allows users to store plain text data
	// Requires the 'text' flag to be provided
	// Accepts optional 'metadata' flag
	// Returns a *cobra.Command instance
	CreateTextCommand() *cobra.Command

	// CreateBinaryCommand creates a cobra command for adding binary content
	// Allows users to upload files as binary content
	// Requires the 'file' flag to be provided
	// Accepts optional 'metadata' flag
	// Returns a *cobra.Command instance
	CreateBinaryCommand() *cobra.Command

	// CreateBankCardCommand creates a cobra command for adding bank card data
	// Allows users to store secure bank card information
	// Requires 'number', 'expires_at', 'owner', and 'cvv' flags to be provided
	// Accepts optional 'metadata' flag
	// Returns a *cobra.Command instance
	CreateBankCardCommand() *cobra.Command

	// CreateLoginPassCommand creates a cobra command for adding login+password data
	// Allows users to store secure login+password information
	// Requires 'login' and 'password' flags to be provided
	// Accepts optional 'metadata' flag
	// Returns a *cobra.Command instance
	CreateLoginPassCommand() *cobra.Command

	// UpdateCommand creates a cobra command for updating any data
	// Allows users to update data on server
	// Requires the 'id' flag to be provided
	// Accepts various flags depending on content type (login/password, bank card, text, file)
	// Returns a *cobra.Command instance
	UpdateCommand() *cobra.Command

	// DeleteCommand creates a cobra command for deleting any data
	// Allows users to delete data on server by the given ID
	// Requires the 'id' flag to be provided
	// Returns a *cobra.Command instance
	DeleteCommand() *cobra.Command
}

// ContentHandler is a struct that implements IContentHandler interface
// Manages content operations through the provided service
type ContentHandler struct {
	service services.IGophKeeperService
}

// NewContentHandler creates a new instance of ContentHandler
// Initializes the handler with the provided service
func NewContentHandler(service services.IGophKeeperService) *ContentHandler {
	return &ContentHandler{service: service}
}

// GetContentMetaCommand creates a cobra command for retrieving content metadata
// Allows users to view stored data metadata
func (c ContentHandler) GetContentMetaCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "getContent",
		Short: "Get existing data stored",
		Run:   c.service.GetContentMeta,
	}
	return cmd
}

// GetContentCommand creates a cobra command for retrieving content by ID
// Allows users to fetch specific content using its ID
func (c ContentHandler) GetContentCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "getContentByID",
		Short: "Get existing data by ID",
		Run:   c.service.GetContent,
	}
	cmd.Flags().StringP("id", "i", "", "content ID to retrieve")
	if err := cmd.MarkFlagRequired("id"); err != nil {
		log.Fatal(err)
	}
	return cmd
}

// CreateTextCommand creates a cobra command for adding text content
// Allows users to store plain text data
func (c ContentHandler) CreateTextCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "createText",
		Short: "Add text data",
		Run:   c.service.CreateText,
	}
	cmd.Flags().StringP("text", "t", "", "text data to store")
	cmd.Flags().StringP("metadata", "m", "", "metadata (optional)")
	if err := cmd.MarkFlagRequired("text"); err != nil {
		log.Fatal(err)
	}
	return cmd
}

// CreateBinaryCommand creates a cobra command for adding binary content
// Allows users to upload files as binary content
func (c ContentHandler) CreateBinaryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "createFile",
		Short: "Add binary content from file (by filepath)",
		Run:   c.service.CreateBinary,
	}
	cmd.Flags().StringP("file", "f", "", "file path")
	cmd.Flags().StringP("metadata", "m", "", "metadata (optional)")
	if err := cmd.MarkFlagRequired("file"); err != nil {
		log.Fatal(err)
	}
	return cmd
}

// CreateBankCardCommand creates a cobra command for adding bank card data
// Allows users to store secure bank card information
func (c ContentHandler) CreateBankCardCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "createBankCardContent",
		Short: "Add bank card data",
		Run:   c.service.CreateBankCard,
	}
	cmd.Flags().StringP("number", "n", "", "card number")
	cmd.Flags().StringP("expires_at", "e", "", "expiration data (MM/YY)")
	cmd.Flags().StringP("owner", "o", "", "card owner")
	cmd.Flags().StringP("cvv", "c", "", "CVV")
	cmd.Flags().StringP("metadata", "m", "", "metadata (optional)")

	for _, v := range []string{"number", "expires_at", "owner", "cvv"} {
		if err := cmd.MarkFlagRequired(v); err != nil {
			log.Fatal(err)
		}
	}
	return cmd
}

// CreateLoginPassCommand creates a cobra command for adding login+password data
// Allows users to store secure login+password information
func (c ContentHandler) CreateLoginPassCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "createLoginPassContent",
		Short: "Add login password data",
		Run:   c.service.CreateLoginPass,
	}
	cmd.Flags().StringP("login", "l", "", "login")
	cmd.Flags().StringP("password", "p", "", "password")
	cmd.Flags().StringP("metadata", "m", "", "metadata (optional)")

	for _, v := range []string{"login", "password"} {
		if err := cmd.MarkFlagRequired(v); err != nil {
			log.Fatal(err)
		}
	}
	return cmd
}

// UpdateCommand creates a cobra command for updating any data
// Allows users to update data on server
func (c ContentHandler) UpdateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "updateContent",
		Short: "Update existing data",
		Run:   c.service.Update,
	}

	cmd.Flags().StringP("id", "i", "", "content ID to update")
	cmd.Flags().StringP("metadata", "m", "", "metadata (optional)")

	if err := cmd.MarkFlagRequired("id"); err != nil {
		log.Fatal(err)
	}

	cmd.Flags().StringP("login", "l", "", "login")
	cmd.Flags().StringP("password", "p", "", "password")

	cmd.Flags().StringP("number", "n", "", "card number")
	cmd.Flags().StringP("expires_at", "e", "", "expiration data (MM/YY)")
	cmd.Flags().StringP("owner", "o", "", "card owner")
	cmd.Flags().StringP("cvv", "c", "", "CVV")

	cmd.Flags().StringP("file", "f", "", "file path")

	cmd.Flags().StringP("text", "t", "", "text data to store")

	return cmd
}

// DeleteCommand creates a cobra command for deleting any data
// Allows users to delete data on server by the given ID
func (c ContentHandler) DeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deleteContentByID",
		Short: "Delete existing data by ID",
		Run:   c.service.Delete,
	}
	cmd.Flags().StringP("id", "i", "", "content ID to delete")
	if err := cmd.MarkFlagRequired("id"); err != nil {
		log.Fatal(err)
	}
	return cmd
}
