// Package repositories contains interface and its implementations for the interaction with the server.
package repositories

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/clearthree/gophkeeper/internal/client/config"
	"github.com/clearthree/gophkeeper/internal/entities"
	pb "github.com/clearthree/gophkeeper/internal/grpc/proto"
	"github.com/clearthree/gophkeeper/internal/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	md "google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// IGophKeeperRepository defines the interface for interacting with the GophKeeper repository.
// It provides methods for authentication, registration, and content management.
type IGophKeeperRepository interface {
	// IsAuthenticated checks if the current user is authenticated.
	// Returns true if the user has a valid authentication token, false otherwise.
	IsAuthenticated() bool

	// Authenticate performs user authentication with the server.
	// Sends username and password to the authentication service.
	// Returns an error if authentication fails.
	Authenticate(ctx context.Context, username, password string) error

	// Register creates a new user account.
	// Sends registration request with username and password to the authentication service.
	// Returns an error if registration fails.
	Register(ctx context.Context, username, password string) error

	// GetUserContent retrieves all content metadata for the authenticated user.
	// Returns a list of content metadata and an error if any.
	GetUserContent(ctx context.Context) ([]*entities.ContentMeta, error)

	// GetTextContentByID retrieves text content by its ID.
	// Returns the content as a string and an error if any.
	GetTextContentByID(ctx context.Context, contentID string) (content string, err error)

	// GetBinaryContentByID downloads binary content by its ID to a specified file.
	// Saves the content to the specified filename.
	// Returns an error if download fails.
	GetBinaryContentByID(ctx context.Context, contentID string, filename string) (err error)

	// UploadTextContent uploads text content to the server.
	// Splits the text into chunks and sends them via gRPC stream.
	// Returns content metadata and an error if any.
	UploadTextContent(ctx context.Context, text string, contentType pb.ContentType, metadata string) (*entities.ContentMeta, error)

	// UploadBinaryContent uploads binary content from a file to the server.
	// Reads the file in chunks and sends them via gRPC stream.
	// Returns content metadata and an error if any.
	UploadBinaryContent(ctx context.Context, filepath string, metadata string) (*entities.ContentMeta, error)

	// UpdateTextContent updates existing text content on the server.
	// Checks version conflicts and sends content in chunks.
	// Returns updated content metadata and an error if any.
	UpdateTextContent(ctx context.Context, contentID string, text string, metadata string, version uint32) (*entities.ContentMeta, error)

	// UpdateBinaryContent updates existing binary content on the server.
	// Checks version conflicts and sends content in chunks.
	// Returns updated content metadata and an error if any.
	UpdateBinaryContent(ctx context.Context, contentID string, filepath string, metadata string, version uint32) (*entities.ContentMeta, error)

	// DeleteContent deletes content by ID from the server.
	// Returns an error if deletion fails.
	DeleteContent(ctx context.Context, contentID string) error
}

// Error constants for various repository errors
var (
	ErrNotAuthenticated           = errors.New("not authenticated")
	ErrUserNotFound               = errors.New("user not found")
	ErrPasswordIsIncorrect        = errors.New("password is incorrect")
	ErrLoginAlreadyTaken          = errors.New("login already taken")
	ErrNewerVersionExists         = errors.New("newer version of content already exists")
	ErrContentDoesntBelongsToUser = errors.New("content doesn't belong to user")
	ErrContentNotFound            = errors.New("no content found")
)

var (
	authKey     = "authorization"
	setTokenKey = "set-token"
)

// GophKeeperRPCRepository is the implementation of the IGophKeeperRepository interface.
// It handles communication with the GophKeeper service via gRPC.
type GophKeeperRPCRepository struct {
	authClient    pb.GophKeeperAuthServiceClient
	contentClient pb.GophKeeperServiceClient
	token         string
}

// NewGophKeeperRPCRepository creates a new instance of GophKeeperRPCRepository.
// It initializes the repository with the provided gRPC clients.
func NewGophKeeperRPCRepository(authClient pb.GophKeeperAuthServiceClient, contentClient pb.GophKeeperServiceClient) *GophKeeperRPCRepository {
	token := readToken()
	return &GophKeeperRPCRepository{authClient: authClient, contentClient: contentClient, token: token}
}

func (g GophKeeperRPCRepository) cacheToken(token string) {
	file, err := os.OpenFile(config.Settings.TokenFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		logger.Log.Error(err.Error())
		return
	}
	defer func(file *os.File) {
		closeErr := file.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr)
		}
	}(file)
	_, err = file.WriteString(token)
	if err != nil {
		logger.Log.Error(err.Error())
		return
	}
	g.token = token
}

// IsAuthenticated checks if the user is authenticated by verifying the presence of a token.
func (g GophKeeperRPCRepository) IsAuthenticated() bool {
	return g.token != ""
}

// Authenticate performs user authentication with the server.
// It sends username and password to the authentication service and handles responses.
func (g GophKeeperRPCRepository) Authenticate(ctx context.Context, username, password string) error {
	var trailer md.MD
	_, err := g.authClient.Authenticate(ctx, &pb.LoginPasswordPayload{Login: username, Password: password}, grpc.Trailer(&trailer))
	if err != nil {
		responseStatus, ok := status.FromError(err)
		if !ok {
			return err
		}
		switch responseStatus.Code() {
		case codes.NotFound:
			return ErrUserNotFound
		case codes.PermissionDenied:
			return ErrPasswordIsIncorrect
		default:
			return err
		}
	}
	if tokenValues := trailer.Get(setTokenKey); len(tokenValues) > 0 {
		token := tokenValues[0]
		if token == "" {
			return ErrNotAuthenticated
		}
		g.cacheToken(tokenValues[0])
	}
	return nil
}

// Register creates a new user account.
// It sends registration request with username and password to the authentication service.
func (g GophKeeperRPCRepository) Register(ctx context.Context, username, password string) error {
	var trailer md.MD
	_, err := g.authClient.Register(ctx, &pb.LoginPasswordPayload{Login: username, Password: password}, grpc.Trailer(&trailer))
	if err != nil {
		responseStatus, ok := status.FromError(err)
		if !ok {
			return err
		}
		switch responseStatus.Code() {
		case codes.AlreadyExists:
			return ErrLoginAlreadyTaken
		case codes.PermissionDenied:
			return ErrPasswordIsIncorrect
		default:
			return err

		}
	}
	if tokenValues := trailer.Get(setTokenKey); len(tokenValues) > 0 {
		token := tokenValues[0]
		if token == "" {
			return ErrNotAuthenticated
		}
		g.cacheToken(tokenValues[0])
	}
	return nil
}

// GetUserContent retrieves all content metadata for the authenticated user.
func (g GophKeeperRPCRepository) GetUserContent(ctx context.Context) ([]*entities.ContentMeta, error) {
	if g.token == "" {
		return nil, ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	resp, err := g.contentClient.GetUserContent(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	response := make([]*entities.ContentMeta, 0)
	for _, v := range resp.GetContentMeta() {
		response = append(response, &entities.ContentMeta{
			ID:       v.Id,
			UserID:   v.UserId,
			Type:     v.Type,
			Metadata: v.Metadata,
			Version:  v.Version,
		})
	}
	return response, nil
}

// GetTextContentByID retrieves text content by its ID.
func (g GophKeeperRPCRepository) GetTextContentByID(ctx context.Context, contentID string) (content string, err error) {
	if g.token == "" {
		return "", ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	responseStream, err := g.contentClient.GetContentByID(ctx, &pb.GetContentRequest{Id: contentID})
	if err != nil {
		return "", err
	}
	var contentBody = make([]byte, 0)
	for {
		resp, recvErr := responseStream.Recv()
		if recvErr == io.EOF {
			if resp != nil {
				contentBody = append(contentBody, resp.Chunk...)
			}
			break
		}
		if recvErr != nil {
			return "", recvErr
		}
		contentBody = append(contentBody, resp.Chunk...)
	}
	return string(contentBody), nil
}

// GetBinaryContentByID downloads binary content by its ID to a specified file.
func (g GophKeeperRPCRepository) GetBinaryContentByID(ctx context.Context, contentID string, filename string) (err error) {
	if g.token == "" {
		return ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	responseStream, err := g.contentClient.GetContentByID(ctx, &pb.GetContentRequest{Id: contentID})
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		closeErr := file.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr)
		}
	}(file)

	for {
		resp, recvErr := responseStream.Recv()
		if recvErr == io.EOF {
			if resp != nil {
				if _, writeErr := file.Write(resp.Chunk); writeErr != nil {
					return writeErr
				}
			}
			break
		}
		if recvErr != nil {
			return recvErr
		}

		if _, writeErr := file.Write(resp.Chunk); writeErr != nil {
			return writeErr
		}
	}
	return nil
}

// UploadTextContent uploads text content to the server.
// The function splits the text into chunks and sends them via gRPC stream.
func (g GophKeeperRPCRepository) UploadTextContent(ctx context.Context, text string, contentType pb.ContentType, metadata string) (*entities.ContentMeta, error) {
	if g.token == "" {
		return nil, ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	createStream, err := g.contentClient.CreateContent(ctx)
	if err != nil {
		return nil, err
	}
	payload := []byte(text)
	for {
		var chunk []byte
		if len(payload) > config.Settings.BufferSize {
			chunk = payload[:config.Settings.BufferSize]
		} else {
			chunk = payload
		}
		streamErr := createStream.Send(&pb.CreateContentRequest{
			Type:     contentType,
			Metadata: metadata,
			Chunk:    chunk,
		})
		if streamErr != nil {
			return nil, streamErr
		}
		if len(payload) > config.Settings.BufferSize {
			payload = payload[config.Settings.BufferSize:]
		} else {
			break
		}
	}
	response, err := createStream.CloseAndRecv()
	if err != nil {
		return nil, err
	}
	result := &entities.ContentMeta{
		ID:       response.GetId(),
		UserID:   response.GetUserId(),
		Type:     response.GetType(),
		Metadata: response.GetMetadata(),
		Version:  response.GetVersion(),
	}
	return result, nil
}

// UploadBinaryContent uploads binary content from a file to the server.
// The function reads the file in chunks and sends them via gRPC stream.
func (g GophKeeperRPCRepository) UploadBinaryContent(ctx context.Context, filepath string, metadata string) (*entities.ContentMeta, error) {
	if g.token == "" {
		return nil, ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	createStream, err := g.contentClient.CreateContent(ctx)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath, os.O_RDONLY, 0755)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		closeErr := file.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr)
		}
	}(file)

	for {
		bytes := make([]byte, config.Settings.BufferSize)
		bytesRead, readErr := file.Read(bytes)
		if readErr == io.EOF {
			if bytesRead > 0 {
				sendErr := createStream.Send(&pb.CreateContentRequest{
					Type:     pb.ContentType_BINARY,
					Chunk:    bytes[:bytesRead],
					Metadata: metadata,
				})
				if sendErr != nil {
					return nil, sendErr
				}
			}
			break
		}
		if readErr != nil {
			return nil, readErr
		}
		sendErr := createStream.Send(&pb.CreateContentRequest{
			Type:     pb.ContentType_BINARY,
			Chunk:    bytes[:bytesRead],
			Metadata: metadata,
		})
		if sendErr != nil {
			return nil, sendErr
		}
	}
	responseStream, err := createStream.CloseAndRecv()
	if err != nil {
		return nil, err
	}
	result := &entities.ContentMeta{
		ID:       responseStream.GetId(),
		UserID:   responseStream.GetUserId(),
		Type:     responseStream.GetType(),
		Metadata: responseStream.GetMetadata(),
		Version:  responseStream.GetVersion(),
	}
	return result, nil
}

// UpdateTextContent updates existing text content on the server.
// The function checks version conflicts and sends content in chunks.
func (g GophKeeperRPCRepository) UpdateTextContent(ctx context.Context, contentID string, text string, metadata string, version uint32) (*entities.ContentMeta, error) {
	if g.token == "" {
		return nil, ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	updateStream, err := g.contentClient.UpdateContent(ctx)
	if err != nil {
		return nil, err
	}
	payload := []byte(text)
	for {
		var chunk []byte
		if len(payload) > config.Settings.BufferSize {
			chunk = payload[:config.Settings.BufferSize]
		} else {
			chunk = payload
		}
		streamErr := updateStream.Send(&pb.UpdateContentRequest{
			Id:       contentID,
			Metadata: metadata,
			Version:  version,
			Chunk:    chunk,
		})
		if streamErr != nil {
			responseStatus, ok := status.FromError(streamErr)
			if !ok {
				return nil, streamErr
			}
			switch responseStatus.Code() {
			case codes.Aborted:
				return nil, ErrNewerVersionExists
			case codes.PermissionDenied:
				return nil, ErrContentDoesntBelongsToUser
			case codes.NotFound:
				return nil, ErrContentNotFound
			default:
				return nil, streamErr
			}
		}
		if len(payload) > config.Settings.BufferSize {
			payload = payload[config.Settings.BufferSize:]
		} else {
			break
		}
	}
	response, err := updateStream.CloseAndRecv()
	if err != nil {
		return nil, err
	}
	result := &entities.ContentMeta{
		ID:       response.GetId(),
		UserID:   response.GetUserId(),
		Type:     response.GetType(),
		Metadata: response.GetMetadata(),
		Version:  response.GetVersion(),
	}
	return result, nil
}

// UpdateBinaryContent updates existing binary content on the server.
// The function checks version conflicts and sends content in chunks.
func (g GophKeeperRPCRepository) UpdateBinaryContent(ctx context.Context, contentID string, filepath string, metadata string, version uint32) (*entities.ContentMeta, error) {
	if g.token == "" {
		return nil, ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	updateStream, err := g.contentClient.UpdateContent(ctx)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath, os.O_RDONLY, 0755)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		closeErr := file.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr)
		}
	}(file)

	for {
		bytes := make([]byte, config.Settings.BufferSize)
		bytesRead, readErr := file.Read(bytes)
		if readErr == io.EOF {
			if bytesRead > 0 {
				sendErr := updateStream.Send(&pb.UpdateContentRequest{
					Id:       contentID,
					Chunk:    bytes[:bytesRead],
					Metadata: metadata,
					Version:  version,
				})
				if sendErr != nil {
					return nil, sendErr
				}
			}
			break
		}
		if readErr != nil {
			return nil, readErr
		}
		sendErr := updateStream.Send(&pb.UpdateContentRequest{
			Id:       contentID,
			Chunk:    bytes[:bytesRead],
			Metadata: metadata,
			Version:  version,
		})
		if sendErr != nil {
			responseStatus, ok := status.FromError(sendErr)
			if !ok {
				return nil, sendErr
			}
			switch responseStatus.Code() {
			case codes.Aborted:
				return nil, ErrNewerVersionExists
			case codes.PermissionDenied:
				return nil, ErrContentDoesntBelongsToUser
			case codes.NotFound:
				return nil, ErrContentNotFound
			default:
				return nil, sendErr
			}
		}
	}
	responseStream, err := updateStream.CloseAndRecv()
	if err != nil {
		return nil, err
	}
	result := &entities.ContentMeta{
		ID:       responseStream.GetId(),
		UserID:   responseStream.GetUserId(),
		Type:     responseStream.GetType(),
		Metadata: responseStream.GetMetadata(),
		Version:  responseStream.GetVersion(),
	}
	return result, nil
}

// DeleteContent deletes content by ID from the server.
func (g GophKeeperRPCRepository) DeleteContent(ctx context.Context, contentID string) error {
	if g.token == "" {
		return ErrNotAuthenticated
	}
	ctx = md.NewOutgoingContext(ctx, md.Pairs(authKey, "Bearer "+g.token))
	_, err := g.contentClient.DeleteContent(ctx, &pb.DeleteContentRequest{
		Id: contentID,
	})
	if err != nil {
		responseStatus, ok := status.FromError(err)
		if !ok {
			return err
		}
		switch responseStatus.Code() {
		case codes.NotFound:
			return ErrContentNotFound
		default:
			return err
		}
	}
	return nil
}

func readToken() string {
	file, err := os.OpenFile(config.Settings.TokenFile, os.O_RDONLY, 0755)
	if err != nil {
		logger.Log.Error(err.Error())
		return ""
	}
	defer func(file *os.File) {
		closeErr := file.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr)
		}
	}(file)
	buffer := make([]byte, config.Settings.BufferSize)
	read, err := file.Read(buffer)
	if err != nil {
		logger.Log.Error(err.Error())
		return ""
	}
	buffer = buffer[:read]
	token := string(buffer)
	return token
}
