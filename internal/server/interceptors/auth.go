// Package interceptors stores all the required types for the authentication
package interceptors

import (
	"context"
	"errors"
	"time"

	"github.com/clearthree/gophkeeper/internal/logger"
	"github.com/clearthree/gophkeeper/internal/server/config"
	"github.com/golang-jwt/jwt/v4"
	middleware "github.com/grpc-ecosystem/go-grpc-middleware/v2"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// UserIDKeyType defines the type for user ID key in context
type UserIDKeyType string

// UserIDKey is a constant representing the key for user ID in context
const UserIDKey UserIDKeyType = "UserID"

var setTokenKey = "set-token"

// ErrWrongAlgorithm is an error for unexpected signing method
var ErrWrongAlgorithm = errors.New("unexpected signing method")

// ErrTokenIsNotValid is an error for invalid token
var ErrTokenIsNotValid = errors.New("invalid token passed")

// Claims defines the structure for JWT claims
type Claims struct {
	jwt.RegisteredClaims
	UserID uint64 `json:"user_id"`
}

// AuthFunc defines the type for authentication function
type AuthFunc func(ctx context.Context) (context.Context, error)

// GenerateJWTString creates a JWT token for the given user ID
// Returns the token string and any error encountered during generation
func GenerateJWTString(userID uint64) (string, error) {
	if userID == 0 {
		return "", errors.New("invalid user id")
	}
	issueTime := time.Now()
	expireTime := issueTime.Add(time.Hour * time.Duration(config.Settings.JWTExpireHours))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "clearthree",
			IssuedAt:  jwt.NewNumericDate(issueTime),
			ExpiresAt: jwt.NewNumericDate(expireTime),
		},
		UserID: userID,
	})

	tokenString, err := token.SignedString([]byte(config.Settings.SecretKey))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// GetUserID extracts the user ID from a JWT token
// Returns the user ID and any error encountered during parsing
func GetUserID(tokenString string) (uint64, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				logger.Log.Warnf("unexpected signing method: %v", t.Header["alg"])
				return nil, ErrWrongAlgorithm
			}
			return []byte(config.Settings.SecretKey), nil
		})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return claims.UserID, err
		}
		return 0, err
	}

	if !token.Valid {
		logger.Log.Info("Token is not valid")
		return 0, ErrTokenIsNotValid
	}

	return claims.UserID, nil
}

// BearerSetAuthFunc sets the JWT token in the response metadata
// Returns an error if token generation fails
func BearerSetAuthFunc(ctx context.Context) error {
	if userIDFromCtx := ctx.Value(UserIDKey); userIDFromCtx != nil {
		userID := userIDFromCtx.(uint64)
		JWTString, genErr := GenerateJWTString(userID)
		if genErr != nil {
			return status.Error(codes.Internal, genErr.Error())
		}
		_ = grpc.SetTrailer(ctx, metadata.Pairs(setTokenKey, JWTString))
		return nil
	}
	return nil
}

// BearerAuthUnaryInterceptor returns a new unary server interceptors that performs per-request auth.
func BearerAuthUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if isExcludedFromAuthMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		var newCtx context.Context
		var err error
		token, err := auth.AuthFromMD(ctx, "bearer")
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}
		userID, tokenErr := GetUserID(token)
		if tokenErr != nil {
			logger.Log.Error(tokenErr)
			return nil, status.Error(codes.Unauthenticated, tokenErr.Error())
		}
		if userID == 0 {
			return nil, status.Error(codes.Unauthenticated, errors.New("invalid user id").Error())
		}
		newCtx = context.WithValue(ctx, UserIDKey, userID)
		return handler(newCtx, req)
	}
}

// BearerAuthStreamInterceptor returns a new unary server interceptors that performs per-request auth.
func BearerAuthStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if isExcludedFromAuthMethod(info.FullMethod) {
			return handler(srv, stream)
		}

		var newCtx context.Context
		var err error
		ctx := stream.Context()
		token, err := auth.AuthFromMD(ctx, "bearer")
		if err != nil {
			return status.Error(codes.Unauthenticated, err.Error())
		}
		userID, tokenErr := GetUserID(token)
		if tokenErr != nil {
			logger.Log.Error(tokenErr)
			return status.Error(codes.Unauthenticated, tokenErr.Error())
		}
		if userID == 0 {
			return status.Error(codes.Unauthenticated, errors.New("invalid user id").Error())
		}
		newCtx = context.WithValue(ctx, UserIDKey, userID)
		wrapped := middleware.WrapServerStream(stream)
		wrapped.WrappedContext = newCtx
		return handler(srv, wrapped)
	}
}

func isExcludedFromAuthMethod(method string) bool {
	excluded := map[string]struct{}{
		"/grpc.GophKeeperAuthService/Authenticate": {},
		"/grpc.GophKeeperAuthService/Register":     {},
	}
	_, ok := excluded[method]
	return ok
}
