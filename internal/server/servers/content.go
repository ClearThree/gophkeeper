// Package servers contains implementations of GRPC-servers, generated from protobuf
package servers

import (
	"context"
	"errors"
	"io"

	"github.com/clearthree/gophkeeper/internal/entities"
	pb "github.com/clearthree/gophkeeper/internal/grpc/proto"
	"github.com/clearthree/gophkeeper/internal/server/interceptors"
	"github.com/clearthree/gophkeeper/internal/server/repositories"
	"github.com/clearthree/gophkeeper/internal/server/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ContentServer implements gRPC server for content operations
type ContentServer struct {
	pb.UnimplementedGophKeeperServiceServer
	contentService services.IContentService
}

// NewContentServer creates a new instance of ContentServer
func NewContentServer(contentService services.IContentService) *ContentServer {
	return &ContentServer{
		contentService: contentService,
	}
}

// GetUserContent retrieves all content metadata for authenticated user
func (cs ContentServer) GetUserContent(ctx context.Context, _ *emptypb.Empty) (*pb.GetContentMetaResponse, error) {
	userIDRaw := ctx.Value(interceptors.UserIDKey)
	if userIDRaw == nil {
		return nil, status.Error(codes.Unauthenticated, "user is not authenticated")
	}
	userID := userIDRaw.(uint64)
	userContent, err := cs.contentService.GetUserContent(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	responseData := make([]*pb.ContentMeta, len(userContent))
	for i, content := range userContent {
		responseData[i] = &pb.ContentMeta{
			Id:       content.ID,
			UserId:   content.UserID,
			Version:  content.Version,
			Type:     content.Type,
			Metadata: content.Metadata,
		}
	}
	return &pb.GetContentMetaResponse{ContentMeta: responseData}, nil
}

// GetContentByID streams content data by ID for authenticated user
func (cs ContentServer) GetContentByID(payload *pb.GetContentRequest, responseStream grpc.ServerStreamingServer[pb.GetContentResponse]) error {
	ctx := responseStream.Context()
	userIDRaw := ctx.Value(interceptors.UserIDKey)
	if userIDRaw == nil {
		return status.Error(codes.Unauthenticated, "user is not authenticated")
	}
	userID := userIDRaw.(uint64)
	contentChannel, errorChannel := cs.contentService.GetContentByID(ctx, userID, payload.Id)
	for {
		select {
		case <-ctx.Done():
			return status.Error(codes.Canceled, "context canceled")
		case err := <-errorChannel:
			switch {
			case errors.Is(err, repositories.ErrContentDoesntBelongsToThisUser):
				return status.Error(codes.PermissionDenied, err.Error())
			case errors.Is(err, repositories.ErrContentNotFound):
				return status.Error(codes.NotFound, err.Error())
			case err == nil:
				return err
			default:
				return status.Error(codes.Internal, err.Error())
			}
		case content, more := <-contentChannel:
			if !more {
				return nil
			}
			err := responseStream.Send(&pb.GetContentResponse{
				Id:    payload.Id,
				Chunk: content,
			})
			if err != nil {
				return status.Error(codes.Internal, err.Error())
			}
		}
	}

}

// CreateContent handles client streaming request to create new content
func (cs ContentServer) CreateContent(stream grpc.ClientStreamingServer[pb.CreateContentRequest, pb.ContentMeta]) error {
	ctx := stream.Context()
	userIDRaw := ctx.Value(interceptors.UserIDKey)
	if userIDRaw == nil {
		return status.Error(codes.Unauthenticated, "user is not authenticated")
	}
	userID := userIDRaw.(uint64)
	contentChannel := make(chan []byte)
	resultChannel := make(chan *entities.ContentMeta)
	errorChannel := make(chan error)
	data, err := stream.Recv()
	go func() {
		for {
			if err == io.EOF {
				close(contentChannel)
				break
			}
			if err != nil {
				errorChannel <- err
			}
			contentChannel <- data.GetChunk()

			data, err = stream.Recv()
		}
	}()
	if data == nil {
		return nil
	}
	go cs.contentService.CreateContent(ctx, userID, int(data.Type), data.Metadata, contentChannel, resultChannel, errorChannel)
	select {
	case <-ctx.Done():
		return status.Error(codes.Canceled, "context canceled")
	case err = <-errorChannel:
		switch {
		case errors.Is(err, repositories.ErrContentDoesntBelongsToThisUser):
			return status.Error(codes.PermissionDenied, err.Error())
		case errors.Is(err, repositories.ErrContentNotFound):
			return status.Error(codes.NotFound, err.Error())
		case errors.Is(err, repositories.ErrVersionIsOutdated):
			return status.Error(codes.Aborted, err.Error())
		default:
			return status.Error(codes.Internal, err.Error())
		}
	case result := <-resultChannel:
		response := &pb.ContentMeta{
			Id:       result.ID,
			UserId:   result.UserID,
			Version:  result.Version,
			Type:     result.Type,
			Metadata: result.Metadata,
		}
		err = stream.SendAndClose(response)
		if err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
	return nil
}

// UpdateContent handles client streaming request to update existing content
func (cs ContentServer) UpdateContent(stream grpc.ClientStreamingServer[pb.UpdateContentRequest, pb.ContentMeta]) error {
	ctx := stream.Context()
	userIDRaw := ctx.Value(interceptors.UserIDKey)
	if userIDRaw == nil {
		return status.Error(codes.Unauthenticated, "user is not authenticated")
	}
	userID := userIDRaw.(uint64)
	contentChannel := make(chan []byte)
	resultChannel := make(chan *entities.ContentMeta)
	errorChannel := make(chan error)
	data, err := stream.Recv()
	go func() {
		for {
			if err == io.EOF {
				close(contentChannel)
				break
			}
			if err != nil {
				errorChannel <- err
			}
			contentChannel <- data.GetChunk()

			data, err = stream.Recv()
		}
	}()
	if data == nil {
		return nil
	}
	go cs.contentService.UpdateContent(ctx, userID, data.Id, data.Version, data.Metadata, contentChannel, resultChannel, errorChannel)
	select {
	case <-ctx.Done():
		return status.Error(codes.Canceled, "context canceled")
	case err = <-errorChannel:
		switch {
		case errors.Is(err, repositories.ErrContentDoesntBelongsToThisUser):
			return status.Error(codes.PermissionDenied, err.Error())
		case errors.Is(err, repositories.ErrContentNotFound):
			return status.Error(codes.NotFound, err.Error())
		case errors.Is(err, repositories.ErrVersionIsOutdated):
			return status.Error(codes.Aborted, err.Error())
		default:
			return status.Error(codes.Internal, err.Error())
		}
	case result := <-resultChannel:
		response := &pb.ContentMeta{
			Id:       result.ID,
			UserId:   result.UserID,
			Version:  result.Version,
			Type:     result.Type,
			Metadata: result.Metadata,
		}
		err = stream.SendAndClose(response)
		if err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
	return nil
}

// DeleteContent removes content by ID for authenticated user
func (cs ContentServer) DeleteContent(ctx context.Context, payload *pb.DeleteContentRequest) (*emptypb.Empty, error) {
	userIDRaw := ctx.Value(interceptors.UserIDKey)
	if userIDRaw == nil {
		return &emptypb.Empty{}, status.Error(codes.Unauthenticated, "user is not authenticated")
	}
	userID := userIDRaw.(uint64)
	err := cs.contentService.DeleteContent(ctx, userID, payload.Id)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrContentDoesntBelongsToThisUser):
			return &emptypb.Empty{}, status.Error(codes.PermissionDenied, err.Error())
		default:
			return &emptypb.Empty{}, status.Error(codes.Internal, err.Error())
		}
	}
	return &emptypb.Empty{}, nil
}
