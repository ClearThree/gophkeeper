// Package services contains interfaces and its implementations for main business-logic of a server.
package services

import (
	"context"

	"github.com/clearthree/gophkeeper/internal/entities"
	"github.com/clearthree/gophkeeper/internal/server/repositories"
)

// IContentService defines the interface for content service operations
type IContentService interface {
	// GetUserContent retrieves all content metadata for a specific user
	GetUserContent(ctx context.Context, userID uint64) ([]*entities.ContentMeta, error)

	// GetContentByID retrieves content data by ID for a specific user
	GetContentByID(ctx context.Context, userID uint64, contentID string) (contentChannel chan []byte, errorChannel chan error)

	// CreateContent creates new content with provided metadata and data
	CreateContent(
		ctx context.Context,
		userID uint64,
		contentType int,
		metadata string,
		contentChannel <-chan []byte,
		resultChannel chan<- *entities.ContentMeta,
		errorChannel chan<- error)

	// UpdateContent updates existing content with new data and metadata
	UpdateContent(
		ctx context.Context,
		userID uint64,
		contentID string,
		version uint32,
		metadata string,
		contentChannel <-chan []byte,
		resultChannel chan<- *entities.ContentMeta,
		errorChannel chan<- error)

	// DeleteContent removes content by ID for a specific user
	DeleteContent(ctx context.Context, userID uint64, contentID string) error
}

// ContentService implements content service operations
type ContentService struct {
	contentRepo repositories.IContentRepository
	doneChan    chan struct{}
}

// NewContentService creates a new instance of ContentService
func NewContentService(contentRepo repositories.IContentRepository, doneChan chan struct{}) *ContentService {
	return &ContentService{contentRepo: contentRepo, doneChan: doneChan}
}

// GetUserContent retrieves all content metadata for a specific user
func (c ContentService) GetUserContent(ctx context.Context, userID uint64) ([]*entities.ContentMeta, error) {
	return c.contentRepo.GetUserContent(ctx, userID)
}

// GetContentByID retrieves content data by ID for a specific user
func (c ContentService) GetContentByID(ctx context.Context, userID uint64, contentID string) (contentChannel chan []byte, errorChannel chan error) {
	errorChannel = make(chan error)
	contentChannel = make(chan []byte)
	go c.contentRepo.GetContentByID(ctx, userID, contentID, contentChannel, errorChannel)
	return contentChannel, errorChannel
}

// CreateContent creates new content with provided metadata and data
func (c ContentService) CreateContent(
	ctx context.Context,
	userID uint64,
	contentType int,
	metadata string,
	contentChannel <-chan []byte,
	resultChannel chan<- *entities.ContentMeta,
	errorChannel chan<- error) {

	result, err := c.contentRepo.CreateContent(ctx, userID, contentType, metadata, contentChannel)
	if err != nil {
		errorChannel <- err
	}
	resultChannel <- result
}

// UpdateContent updates existing content with new data and metadata
func (c ContentService) UpdateContent(
	ctx context.Context,
	userID uint64,
	contentID string,
	version uint32,
	metadata string,
	contentChannel <-chan []byte,
	resultChannel chan<- *entities.ContentMeta,
	errorChannel chan<- error) {
	result, err := c.contentRepo.UpdateContent(ctx, userID, contentID, version, metadata, contentChannel)
	if err != nil {
		errorChannel <- err
	}
	resultChannel <- result
}

// DeleteContent removes content by ID for a specific user
func (c ContentService) DeleteContent(ctx context.Context, userID uint64, contentID string) error {
	return c.contentRepo.DeleteContent(ctx, userID, contentID)
}
