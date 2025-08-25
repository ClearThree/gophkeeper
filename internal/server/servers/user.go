package servers

import (
	"context"
	"errors"

	pb "github.com/clearthree/gophkeeper/internal/grpc/proto"
	"github.com/clearthree/gophkeeper/internal/server/interceptors"
	"github.com/clearthree/gophkeeper/internal/server/repositories"
	"github.com/clearthree/gophkeeper/internal/server/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// AuthServer implements gRPC server for authentication operations
type AuthServer struct {
	pb.UnimplementedGophKeeperAuthServiceServer
	userService services.IUserService
}

// NewAuthServer creates a new instance of AuthServer
func NewAuthServer(userService services.IUserService) *AuthServer {
	return &AuthServer{
		userService: userService,
	}
}

// Register handles user registration process
//
// This method creates a new user account with provided login and password
func (as *AuthServer) Register(ctx context.Context, payload *pb.LoginPasswordPayload) (*emptypb.Empty, error) {
	if payload.Login == "" || payload.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login or password is empty")
	}
	userID, err := as.userService.Register(ctx, payload.Login, payload.Password)
	if err != nil {
		if errors.Is(err, repositories.ErrLoginAlreadyTaken) {
			return nil, status.Error(codes.AlreadyExists, "login already taken")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	ctx = context.WithValue(ctx, interceptors.UserIDKey, userID)
	err = interceptors.BearerSetAuthFunc(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

// Authenticate handles user authentication process
//
// This method verifies user credentials and returns authentication token if successful
func (as *AuthServer) Authenticate(ctx context.Context, payload *pb.LoginPasswordPayload) (*emptypb.Empty, error) {
	if payload.Login == "" || payload.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login or password is empty")
	}
	userID, err := as.userService.Authenticate(ctx, payload.Login, payload.Password)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		case errors.Is(err, services.ErrPasswordIsIncorrect):
			return nil, status.Error(codes.PermissionDenied, "password is incorrect")
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	ctx = context.WithValue(ctx, interceptors.UserIDKey, userID)
	err = interceptors.BearerSetAuthFunc(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}
