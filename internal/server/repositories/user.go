package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/clearthree/gophkeeper/internal/entities"
	"github.com/clearthree/gophkeeper/internal/logger"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IUserRepository defines the interface for user repository operations
type IUserRepository interface {
	// Create creates a new user in the database
	Create(ctx context.Context, login string, password string) (*entities.User, error)

	// Read retrieves a user by login from the database
	Read(ctx context.Context, login string) (*entities.User, error)
}

// ErrLoginAlreadyTaken is returned when attempting to create a user with an existing login
var ErrLoginAlreadyTaken = errors.New("login already taken")

// ErrUserNotFound is returned when a user with the specified login is not found
var ErrUserNotFound = errors.New("no user found with the given login")

// UserRepository implements user repository operations using PostgreSQL database
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a new instance of UserRepository
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Create creates a new user in the database with provided login and password
func (u UserRepository) Create(ctx context.Context, login string, password string) (*entities.User, error) {
	transaction, txErr := u.pool.Begin(ctx)
	if txErr != nil {
		return &entities.User{}, txErr
	}
	createUserPreparedStmt := "create_user_prepared_stmt"
	_, err := transaction.Prepare(
		ctx, createUserPreparedStmt, `INSERT INTO "user" (login, password) VALUES ($1, $2) RETURNING id, login, password`)
	if err != nil {
		return &entities.User{}, err
	}
	row := transaction.QueryRow(ctx, createUserPreparedStmt, login, password)
	var ID uint64
	var selectedLogin string
	var selectedPassword string
	err = row.Scan(&ID, &selectedLogin, &selectedPassword)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgerrcode.IsIntegrityConstraintViolation(pgErr.Code) {
			logger.Log.Infof("Login %s already taken", login)
			return &entities.User{}, ErrLoginAlreadyTaken
		}
		txErr = transaction.Rollback(ctx)
		if txErr != nil {
			return &entities.User{}, txErr
		}
		return &entities.User{}, err
	}
	txErr = transaction.Commit(ctx)
	if txErr != nil {
		return &entities.User{}, txErr
	}
	return &entities.User{
		ID:       uint64(ID),
		Login:    login,
		Password: password,
	}, nil
}

// Read retrieves user information from the database by login
func (u UserRepository) Read(ctx context.Context, login string) (*entities.User, error) {
	transaction, txErr := u.pool.Begin(ctx)
	if txErr != nil {
		return &entities.User{}, txErr
	}
	readUserByLoginPreparedStmt := "read_user_by_login_prepared_stmt"
	_, err := transaction.Prepare(
		ctx, readUserByLoginPreparedStmt, `SELECT id, login, password FROM "user" where login = $1 and active`)
	if err != nil {
		return &entities.User{}, err
	}
	row := transaction.QueryRow(ctx, readUserByLoginPreparedStmt, login)
	var ID uint64
	var selectedLogin string
	var password string
	err = row.Scan(&ID, &selectedLogin, &password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &entities.User{}, ErrUserNotFound
		}
		return &entities.User{}, err
	}
	user := &entities.User{
		ID:       ID,
		Login:    login,
		Password: password,
	}
	return user, nil
}
