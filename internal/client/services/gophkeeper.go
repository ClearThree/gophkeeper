// Package services contains the interface and its implementation for the main business-logic of client app
package services

import (
	"context"
	"errors"
	"strings"

	// Dependency imports
	"github.com/clearthree/gophkeeper/internal/client/repositories"
	"github.com/clearthree/gophkeeper/internal/client/utils"
	"github.com/clearthree/gophkeeper/internal/entities"
	pb "github.com/clearthree/gophkeeper/internal/grpc/proto"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// IGophKeeperService defines the main interface for GophKeeper service operations.
// This interface provides methods for user authentication, registration, and content management.
type IGophKeeperService interface {
	// Authenticate performs user authentication using provided credentials.
	Authenticate(cmd *cobra.Command, args []string)

	// Register creates a new user account.
	Register(cmd *cobra.Command, args []string)

	// GetContentMeta retrieves metadata for user's content entries.
	GetContentMeta(cmd *cobra.Command, args []string)

	// GetContent retrieves specific content based on ID.
	GetContent(cmd *cobra.Command, args []string)

	// CreateText creates a new text-based content entry.
	CreateText(cmd *cobra.Command, args []string)

	// CreateBinary creates a new binary content entry.
	CreateBinary(cmd *cobra.Command, args []string)

	// CreateBankCard creates a new bank card content entry.
	CreateBankCard(cmd *cobra.Command, args []string)

	// CreateLoginPass creates a new login/password content entry.
	CreateLoginPass(cmd *cobra.Command, args []string)

	// Update modifies existing content entries.
	Update(cmd *cobra.Command, args []string)

	// Delete removes content entries.
	Delete(cmd *cobra.Command, args []string)
}

var (
	topCtx             = context.Background()
	contentSeparator   = "_@_"
	typesToDescription = map[pb.ContentType]string{
		pb.ContentType_AUTH_DATA: "Login/Password",
		pb.ContentType_BINARY:    "File",
		pb.ContentType_TEXT:      "Text",
		pb.ContentType_CARD:      "Card",
	}
)

// GophKeeperService is the main implementation of the IGophKeeperService interface.
// It handles all operations related to user authentication and content management.
type GophKeeperService struct {
	// repo is the repository interface for data operations
	repo repositories.IGophKeeperRepository

	// contentMetaCache stores metadata for content entries
	contentMetaCache map[string]*entities.ContentMeta

	// authenticated indicates whether the user is authenticated
	authenticated bool
}

// NewGophKeeperService creates a new instance of GophKeeperService.
// It initializes the service with the provided repository and authentication status.
func NewGophKeeperService(repo repositories.IGophKeeperRepository) *GophKeeperService {
	authenticated := repo.IsAuthenticated()
	return &GophKeeperService{
		contentMetaCache: make(map[string]*entities.ContentMeta),
		authenticated:    authenticated,
		repo:             repo,
	}
}

// Authenticate performs user authentication using provided login and password.
// It checks the credentials against the repository and updates the authentication status.
func (g GophKeeperService) Authenticate(cmd *cobra.Command, _ []string) {
	login, err := cmd.Flags().GetString("login")
	if err != nil {
		utils.ColorMessage("Error reading login", color.FgHiRed)
		return
	}

	password, err := cmd.Flags().GetString("password")
	if err != nil {
		utils.ColorMessage("Error reading password", color.FgHiRed)
		return
	}

	err = g.repo.Authenticate(topCtx, login, password)
	switch {
	case errors.Is(err, repositories.ErrPasswordIsIncorrect):
		utils.ColorMessage("Password is incorrect", color.FgHiRed)
		return
	case errors.Is(err, repositories.ErrUserNotFound):
		utils.ColorMessage("User not found", color.FgHiRed)
		return
	case err == nil:
	default:
		utils.ColorMessage("Unexpected error authenticating", color.FgHiRed)
		return
	}
	g.authenticated = true
	utils.ColorMessage("User %s authenticated successfully", color.FgHiGreen, login)
}

// Register creates a new user account with the provided credentials.
// It checks for existing login and handles registration errors.
func (g GophKeeperService) Register(cmd *cobra.Command, _ []string) {
	login, err := cmd.Flags().GetString("login")
	if err != nil {
		utils.ColorMessage("Error reading login", color.FgHiRed)
		return
	}

	password, err := cmd.Flags().GetString("password")
	if err != nil {
		utils.ColorMessage("Error reading password", color.FgHiRed)
		return
	}

	err = g.repo.Register(topCtx, login, password)
	switch {
	case errors.Is(err, repositories.ErrLoginAlreadyTaken):
		utils.ColorMessage("Login already taken", color.FgHiRed)
		return
	case err == nil:
	default:
		utils.ColorMessage("Unexpected error authenticating", color.FgHiRed)
		return
	}
	g.authenticated = true
	utils.ColorMessage("User %s registered successfully", color.FgHiGreen, login)
}

func (g GophKeeperService) getContentMeta() {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	contentMeta, err := g.repo.GetUserContent(topCtx)
	if err != nil {
		utils.ColorMessage("Error getting user content", color.FgHiRed)
		return
	}
	for _, v := range contentMeta {
		g.contentMetaCache[v.ID] = v
	}
}

// GetContentMeta retrieves and displays metadata for all user content entries.
func (g GophKeeperService) GetContentMeta(_ *cobra.Command, _ []string) {
	g.getContentMeta()
	g.PrintContentMeta()
}

// GetContent retrieves specific content based on its ID.
// It supports different content types and handles their display accordingly.
func (g GophKeeperService) GetContent(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	g.getContentMeta()
	contentID, err := cmd.Flags().GetString("id")
	if err != nil {
		utils.ColorMessage("Error reading content-id", color.FgHiRed)
		return
	}
	contentMeta, ok := g.contentMetaCache[contentID]
	if !ok {
		utils.ColorMessage("Content meta not found in cache", color.FgHiRed)
		return
	}
	switch contentMeta.Type {
	case pb.ContentType_BINARY:
		utils.ColorMessage("Binary content %s:", color.FgHiGreen, contentID)
		filename := strings.Split(contentMeta.Metadata, contentSeparator)[0]
		contentErr := g.repo.GetBinaryContentByID(topCtx, contentID, filename)
		if contentErr != nil {
			utils.ColorMessage("Error getting binary content", color.FgHiRed)
			return
		}
		utils.ColorMessage("Binary content saved to the file %s", color.FgHiBlue, filename)
		return
	case pb.ContentType_AUTH_DATA:
		utils.ColorMessage("Login/Password content", color.FgHiGreen)
		content, contentErr := g.repo.GetTextContentByID(topCtx, contentID)
		if contentErr != nil {
			utils.ColorMessage("Error getting Login/Password content", color.FgHiRed)
			return
		}
		utils.ColorMessage("Auth content %s:", color.FgHiBlue, contentID)
		utils.ColorMessage("Metadata: %s ", color.FgHiBlue, contentMeta.Metadata)
		parts := strings.Split(content, contentSeparator)
		utils.ColorMessage("Login: %s, password: %s", color.FgHiBlue, parts[0], parts[1])
	case pb.ContentType_TEXT:
		utils.ColorMessage("Text content", color.FgHiGreen)
		content, contentErr := g.repo.GetTextContentByID(topCtx, contentID)
		if contentErr != nil {
			utils.ColorMessage("Error getting text content", color.FgHiRed)
			return
		}
		utils.ColorMessage("Text content %s:", color.FgHiBlue, contentID)
		utils.ColorMessage("Metadata: %s ", color.FgHiBlue, contentMeta.Metadata)
		utils.ColorMessage("Text: %s", color.FgHiBlue, content)
	case pb.ContentType_CARD:
		utils.ColorMessage("Card content", color.FgHiGreen)
		content, contentErr := g.repo.GetTextContentByID(topCtx, contentID)
		if contentErr != nil {
			utils.ColorMessage("Error getting card content", color.FgHiRed)
			return
		}
		utils.ColorMessage("Card content %s:", color.FgHiBlue, contentID)
		utils.ColorMessage("Metadata: %s ", color.FgHiBlue, contentMeta.Metadata)
		parts := strings.Split(content, contentSeparator)
		utils.ColorMessage(
			"Card number: %s, Valid till: %s, CVV: %s, Owner: %s", color.FgHiBlue,
			parts[0], parts[1], parts[2], parts[3])
	}
}

// CreateText creates a new text content entry with provided metadata.
func (g GophKeeperService) CreateText(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	text, err := cmd.Flags().GetString("text")
	if err != nil {
		utils.ColorMessage("Error reading text", color.FgHiRed)
		return
	}
	metadata, err := cmd.Flags().GetString("metadata")
	if err != nil {
		utils.ColorMessage("Error reading text metadata", color.FgHiRed)
		return
	}
	contentMeta, err := g.repo.UploadTextContent(topCtx, text, pb.ContentType_TEXT, metadata)
	if err != nil {
		utils.ColorMessage("Error uploading text", color.FgHiRed)
		return
	}
	g.contentMetaCache[contentMeta.ID] = contentMeta
	utils.ColorMessage("Successfully created text content", color.FgHiGreen)
}

// CreateBinary creates a new binary content entry from a file.
func (g GophKeeperService) CreateBinary(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	filepath, err := cmd.Flags().GetString("file")
	if err != nil {
		utils.ColorMessage("Error reading filepath", color.FgHiRed)
		return
	}
	metadata, err := cmd.Flags().GetString("metadata")
	if err != nil {
		utils.ColorMessage("Error reading file metadata", color.FgHiRed)
	}
	metadata = filepath + contentSeparator + metadata
	contentMeta, err := g.repo.UploadBinaryContent(topCtx, filepath, metadata)
	if err != nil {
		utils.ColorMessage("Error uploading file", color.FgHiRed)
	}
	g.contentMetaCache[contentMeta.ID] = contentMeta
	utils.ColorMessage("Successfully created binary", color.FgHiGreen)
}

// CreateBankCard creates a new bank card content entry.
func (g GophKeeperService) CreateBankCard(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	cardNumber, err := cmd.Flags().GetString("number")
	if err != nil {
		utils.ColorMessage("Error reading card number", color.FgHiRed)
		return
	}
	validTill, err := cmd.Flags().GetString("valid-till")
	if err != nil {
		utils.ColorMessage("Error reading valid-till", color.FgHiRed)
		return
	}
	CVV, err := cmd.Flags().GetString("cvv")
	if err != nil {
		utils.ColorMessage("Error reading CVV", color.FgHiRed)
		return
	}
	owner, err := cmd.Flags().GetString("owner")
	if err != nil {
		utils.ColorMessage("Error reading owner", color.FgHiRed)
		return
	}
	metadata, err := cmd.Flags().GetString("metadata")
	if err != nil {
		utils.ColorMessage("Error reading file metadata", color.FgHiRed)
		return
	}
	text := cardNumber + contentSeparator + validTill + contentSeparator + CVV + contentSeparator + owner
	contentMeta, err := g.repo.UploadTextContent(topCtx, text, pb.ContentType_CARD, metadata)
	if err != nil {
		utils.ColorMessage("Error uploading card data", color.FgHiRed)
		return
	}
	g.contentMetaCache[contentMeta.ID] = contentMeta
	utils.ColorMessage("Successfully created card content", color.FgHiGreen)
}

// CreateLoginPass creates a new login/password content entry.
func (g GophKeeperService) CreateLoginPass(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	login, err := cmd.Flags().GetString("login")
	if err != nil {
		utils.ColorMessage("Error reading login", color.FgHiRed)
		return
	}
	password, err := cmd.Flags().GetString("password")
	if err != nil {
		utils.ColorMessage("Error reading password", color.FgHiRed)
		return
	}
	metadata, err := cmd.Flags().GetString("metadata")
	if err != nil {
		utils.ColorMessage("Error reading file metadata", color.FgHiRed)
		return
	}
	text := login + contentSeparator + password
	contentMeta, err := g.repo.UploadTextContent(topCtx, text, pb.ContentType_AUTH_DATA, metadata)
	if err != nil {
		utils.ColorMessage("Error uploading login", color.FgHiRed)
		return
	}
	g.contentMetaCache[contentMeta.ID] = contentMeta
	utils.ColorMessage("Successfully created login/password content", color.FgHiGreen)
}

// Update updates existing content based on its type.
func (g GophKeeperService) Update(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	g.getContentMeta()
	contentID, err := cmd.Flags().GetString("id")
	if err != nil {
		utils.ColorMessage("Error reading content-id", color.FgHiRed)
		return
	}
	contentMeta, ok := g.contentMetaCache[contentID]
	if !ok {
		utils.ColorMessage("Content metadata not found", color.FgHiRed)
		return
	}

	switch contentMeta.Type {
	case pb.ContentType_BINARY:
		utils.ColorMessage("Binary content %s:", color.FgHiGreen, contentID)
		filepath, contentErr := cmd.Flags().GetString("content-id")
		if contentErr != nil || filepath == "" {
			utils.ColorMessage("Error getting filepath to update content", color.FgHiRed)
			return
		}
		metadata, contentErr := cmd.Flags().GetString("metadata")
		if contentErr != nil {
			utils.ColorMessage("Error reading file metadata", color.FgHiRed)
			return
		}
		contentMetaNew, contentErr := g.repo.UpdateBinaryContent(topCtx, contentID, filepath, metadata, contentMeta.Version+1)
		switch {
		case errors.Is(contentErr, repositories.ErrContentNotFound):
			utils.ColorMessage("Content not found", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrContentDoesntBelongsToUser):
			utils.ColorMessage("Content doesn't belong to user", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrNewerVersionExists):
			utils.ColorMessage("Newer version already exists, try again", color.FgHiRed)
			return
		case contentErr == nil:
		default:
			utils.ColorMessage("Error updating file content", color.FgHiRed)
			return
		}
		g.contentMetaCache[contentMeta.ID] = contentMetaNew
		utils.ColorMessage("Binary content updated successfully", color.FgHiBlue)
		return
	case pb.ContentType_AUTH_DATA:
		utils.ColorMessage("Login/Password content", color.FgHiGreen)
		login, contentErr := cmd.Flags().GetString("login")
		if contentErr != nil || login == "" {
			utils.ColorMessage("Error reading login", color.FgHiRed)
			return
		}
		password, contentErr := cmd.Flags().GetString("password")
		if contentErr != nil || password == "" {
			utils.ColorMessage("Error reading password", color.FgHiRed)
			return
		}
		metadata, contentErr := cmd.Flags().GetString("metadata")
		if contentErr != nil {
			utils.ColorMessage("Error reading metadata", color.FgHiRed)
			return
		}
		text := login + contentSeparator + password
		contentMetaNew, contentErr := g.repo.UpdateTextContent(topCtx, contentID, text, metadata, contentMeta.Version+1)
		switch {
		case errors.Is(contentErr, repositories.ErrContentNotFound):
			utils.ColorMessage("Content not found", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrContentDoesntBelongsToUser):
			utils.ColorMessage("Content doesn't belong to user", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrNewerVersionExists):
			utils.ColorMessage("Newer version already exists, try again", color.FgHiRed)
			return
		case contentErr == nil:
		default:
			utils.ColorMessage("Error updating Login/Password content", color.FgHiRed)
			return
		}
		g.contentMetaCache[contentMeta.ID] = contentMetaNew
		utils.ColorMessage("Login/Password updated successfully", color.FgHiBlue)
		return
	case pb.ContentType_TEXT:
		utils.ColorMessage("Text content", color.FgHiGreen)
		text, contentErr := cmd.Flags().GetString("text")
		if contentErr != nil || text == "" {
			utils.ColorMessage("Error reading text", color.FgHiRed)
			return
		}
		metadata, contentErr := cmd.Flags().GetString("metadata")
		if contentErr != nil {
			utils.ColorMessage("Error reading metadata", color.FgHiRed)
			return
		}
		contentMetaNew, contentErr := g.repo.UpdateTextContent(topCtx, contentID, text, metadata, contentMeta.Version+1)
		switch {
		case errors.Is(contentErr, repositories.ErrContentNotFound):
			utils.ColorMessage("Content not found", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrContentDoesntBelongsToUser):
			utils.ColorMessage("Content doesn't belong to user", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrNewerVersionExists):
			utils.ColorMessage("Newer version already exists, try again", color.FgHiRed)
			return
		case contentErr == nil:
		default:
			utils.ColorMessage("Error updating text content", color.FgHiRed)
			return
		}
		g.contentMetaCache[contentMeta.ID] = contentMetaNew
		utils.ColorMessage("Text content updated successfully", color.FgHiBlue)
		return

	case pb.ContentType_CARD:
		utils.ColorMessage("Card content", color.FgHiGreen)
		cardNumber, contentErr := cmd.Flags().GetString("number")
		if contentErr != nil || cardNumber == "" {
			utils.ColorMessage("Error reading card number", color.FgHiRed)
			return
		}
		validTill, contentErr := cmd.Flags().GetString("valid-till")
		if contentErr != nil || validTill == "" {
			utils.ColorMessage("Error reading valid-till", color.FgHiRed)
			return
		}
		CVV, contentErr := cmd.Flags().GetString("cvv")
		if contentErr != nil || CVV == "" {
			utils.ColorMessage("Error reading CVV", color.FgHiRed)
			return
		}
		owner, contentErr := cmd.Flags().GetString("owner")
		if contentErr != nil || owner == "" {
			utils.ColorMessage("Error reading owner", color.FgHiRed)
			return
		}
		metadata, contentErr := cmd.Flags().GetString("metadata")
		if contentErr != nil {
			utils.ColorMessage("Error reading file metadata", color.FgHiRed)
			return
		}
		text := cardNumber + contentSeparator + validTill + contentSeparator + CVV + contentSeparator + owner
		contentMetaNew, contentErr := g.repo.UpdateTextContent(topCtx, contentID, text, metadata, contentMeta.Version+1)
		switch {
		case errors.Is(contentErr, repositories.ErrContentNotFound):
			utils.ColorMessage("Content not found", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrContentDoesntBelongsToUser):
			utils.ColorMessage("Content doesn't belong to user", color.FgHiRed)
			return
		case errors.Is(contentErr, repositories.ErrNewerVersionExists):
			utils.ColorMessage("Newer version already exists, try again", color.FgHiRed)
			return
		case contentErr == nil:
		default:
			utils.ColorMessage("Error updating card content", color.FgHiRed)
			return
		}
		g.contentMetaCache[contentMeta.ID] = contentMetaNew
		utils.ColorMessage("Text content updated successfully", color.FgHiBlue)
		return
	}
}

// Delete removes content by ID.
func (g GophKeeperService) Delete(cmd *cobra.Command, _ []string) {
	if !g.authenticated {
		utils.ColorMessage("You should authenticate first!", color.FgHiYellow)
		return
	}
	g.getContentMeta()
	contentID, err := cmd.Flags().GetString("id")
	if err != nil {
		utils.ColorMessage("Error reading content-id", color.FgHiRed)
		return
	}
	_, ok := g.contentMetaCache[contentID]
	if !ok {
		utils.ColorMessage("Content metadata not found", color.FgHiRed)
		return
	}
	err = g.repo.DeleteContent(topCtx, contentID)
	if err != nil {
		utils.ColorMessage("Error deleting content", color.FgHiRed)
		return
	}
	utils.ColorMessage("Content deleted", color.FgHiGreen)
}

// PrintContentMeta displays all cached content metadata.
func (g GophKeeperService) PrintContentMeta() {
	for _, v := range g.contentMetaCache {
		utils.ColorMessage("Content %s:", color.FgHiBlue, v.ID)
		utils.ColorMessage("Type: %s", color.FgHiBlue, typesToDescription[v.Type])
		var metadata string
		switch v.Type {
		case pb.ContentType_BINARY:
			metadata = strings.Split(v.Metadata, contentSeparator)[1]
		case pb.ContentType_AUTH_DATA:
			fallthrough
		case pb.ContentType_TEXT:
			fallthrough
		case pb.ContentType_CARD:
			metadata = v.Metadata
		}
		utils.ColorMessage("Metadata: %s", color.FgHiCyan, metadata)
		utils.ColorMessage("--------------------", color.FgHiMagenta)
		println("\n")
	}
}
