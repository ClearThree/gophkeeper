// Package repositories contains interfaces and its implementations for data sources
package repositories

import (
	"context"
	"errors"
	"io"

	"github.com/clearthree/gophkeeper/internal/entities"
	"github.com/clearthree/gophkeeper/internal/logger"
	"github.com/clearthree/gophkeeper/internal/server/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IContentRepository defines the interface for content repository operations
type IContentRepository interface {
	// GetUserContent retrieves all active content entries for a specific user
	GetUserContent(ctx context.Context, userID uint64) ([]*entities.ContentMeta, error)

	// GetContentByID retrieves content by ID and sends it through a channel
	GetContentByID(ctx context.Context, userID uint64, contentID string, contentChannel chan []byte, errorChannel chan error)

	// CreateContent creates a new content entry with metadata and binary data
	CreateContent(ctx context.Context, userID uint64, contentType int, metadata string, contentChannel <-chan []byte) (*entities.ContentMeta, error)

	// UpdateContent updates an existing content entry with new metadata and binary data
	UpdateContent(ctx context.Context, userID uint64, contentID string, version uint32, metadata string, contentChannel <-chan []byte) (*entities.ContentMeta, error)

	// DeleteContent logically deletes content by setting active status to false
	DeleteContent(ctx context.Context, userID uint64, contentID string) error
}

// Errors for content operations
var (
	ErrContentNotFound                = errors.New("no content found with the given ID")
	ErrContentDoesntBelongsToThisUser = errors.New("this content does not belong to this user")
	ErrVersionIsOutdated              = errors.New("newer version of data exists")
)

// ContentRepository struct for handling content operations
type ContentRepository struct {
	pool *pgxpool.Pool
}

// NewContentRepository creates a new instance of ContentRepository
func NewContentRepository(pool *pgxpool.Pool) *ContentRepository {
	return &ContentRepository{pool: pool}
}

// GetUserContent retrieves all active content for a given user
func (c ContentRepository) GetUserContent(ctx context.Context, userID uint64) ([]*entities.ContentMeta, error) {
	txRead, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	getUserContentMeta := "SELECT id, user_id, version, type, metadata FROM content WHERE user_id = $1 and active is true"
	rows, err := txRead.Query(ctx, getUserContentMeta, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.ContentMeta{}, nil
		}
		return nil, err
	}
	if rows.Err() != nil {
		if errors.Is(rows.Err(), pgx.ErrNoRows) {
			return []*entities.ContentMeta{}, nil
		}
		return nil, rows.Err()
	}
	results := make([]*entities.ContentMeta, 0)
	for rows.Next() {
		result := entities.ContentMeta{}
		scanErr := rows.Scan(&result.ID, &result.UserID, &result.Version, &result.Type, &result.Metadata)
		if scanErr != nil {
			return nil, scanErr
		}
		results = append(results, &result)
	}

	err = txRead.Commit(ctx)
	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetContentByID retrieves content by ID and sends it through a channel
func (c ContentRepository) GetContentByID(ctx context.Context, userID uint64, contentID string, contentChannel chan []byte, errorChannel chan error) {
	getMetaQuery := "SELECT id, user_id, version, type, metadata, data_oid from content where id = $1 and active is true"
	result := entities.ContentMetaExtended{}
	row := c.pool.QueryRow(ctx, getMetaQuery, contentID)
	if readErr := row.Scan(&result.ID, &result.UserID, &result.Version, &result.Type, &result.Metadata, &result.OID); readErr != nil {
		if errors.Is(readErr, pgx.ErrNoRows) {
			errorChannel <- ErrContentNotFound
			close(errorChannel)
			close(contentChannel)
			return
		}
		errorChannel <- readErr
		close(errorChannel)
		close(contentChannel)
		return
	}
	if userID != result.UserID {
		errorChannel <- ErrContentDoesntBelongsToThisUser
		close(errorChannel)
		close(contentChannel)
		return
	}
	go func() {
		txRead, err := c.pool.Begin(ctx)
		if err != nil {
			errorChannel <- err
			close(errorChannel)
			close(contentChannel)
			return
		}
		loRead := txRead.LargeObjects()
		obj, err := loRead.Open(ctx, result.OID, pgx.LargeObjectModeRead)
		defer func(obj *pgx.LargeObject) {
			closeErr := obj.Close()
			if closeErr != nil {
				logger.Log.Error(closeErr.Error())
			}
		}(obj)
		if err != nil {
			errorChannel <- err
			close(errorChannel)
			close(contentChannel)
			return
		}
		for {
			select {
			case <-ctx.Done():
				errorChannel <- ctx.Err()
				txErr := txRead.Commit(ctx)
				if txErr != nil {
					errorChannel <- txErr
				}
				close(errorChannel)
				close(contentChannel)
				return

			default:
				buf := make([]byte, config.Settings.BufferSize)
				read, readErr := obj.Read(buf)
				buf = buf[:read]
				if readErr != nil {
					if errors.Is(readErr, io.EOF) {
						if read != 0 {
							contentChannel <- buf
						}
						txErr := txRead.Commit(ctx)
						if txErr != nil {
							errorChannel <- txErr
						}
						close(contentChannel)
						close(errorChannel)
						return
					}
					errorChannel <- readErr
					close(errorChannel)
					close(contentChannel)
					return
				}
				contentChannel <- buf
			}
		}
	}()
}

// CreateContent creates a new content entry in the database along with its metadata and binary data.
func (c ContentRepository) CreateContent(ctx context.Context, userID uint64, contentType int, metadata string, contentChannel <-chan []byte) (*entities.ContentMeta, error) {
	txWrite, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	loWrite := txWrite.LargeObjects()
	oid, err := loWrite.Create(ctx, 0)
	if err != nil {
		return nil, err
	}
	obj, err := loWrite.Open(ctx, oid, pgx.LargeObjectModeRead|pgx.LargeObjectModeWrite)
	if err != nil {
		logger.Log.Infof("Error opening blob. Error: %s", err.Error())
		return nil, err
	}
	defer func(obj *pgx.LargeObject) {
		closeErr := obj.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr.Error())
		}
	}(obj)
	var more = true
	var chunk []byte
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case chunk, more = <-contentChannel:
			if !more {
				break
			}

			loc, objTellErr := obj.Tell()
			if objTellErr != nil {
				logger.Log.Infof("Error in getting the current pointer location %s", objTellErr.Error())
			}
			bytesWritten, writeErr := obj.Write(chunk)
			if writeErr != nil {
				logger.Log.Infof("Error writing bytes to blob %s", writeErr.Error())
				return nil, writeErr
			}
			logger.Log.Debugf("Written %d byte to blob %d.", bytesWritten, oid)

			endLoc, objTellErr := obj.Tell()
			if objTellErr != nil {
				logger.Log.Infof("Error getting the pointer location after writing %s", objTellErr.Error())
			}
			logger.Log.Debugf("Written chunk %d of %d bytes from address %#v to address %#v of the blob %d", chunk, bytesWritten, loc, endLoc, oid)
		}
		if !more {
			break
		}
	}
	queryName := "INSERT INTO content(id, user_id, type, metadata, data_oid) VALUES ($1, $2, $3, $4, $5) RETURNING (id, user_id, version, type, metadata)"
	result := entities.ContentMeta{}
	row := txWrite.QueryRow(ctx, queryName, uuid.New().String(), userID, contentType, metadata, oid)
	if readErr := row.Scan(&result); readErr != nil {
		return nil, readErr
	}
	txErr := txWrite.Commit(ctx)
	if txErr != nil {
		return nil, txErr
	}

	return &result, nil
}

// UpdateContent updates an existing content entry in the database.
func (c ContentRepository) UpdateContent(ctx context.Context, userID uint64, contentID string, version uint32, metadata string, contentChannel <-chan []byte) (*entities.ContentMeta, error) {
	txWrite, err := c.pool.Begin(ctx)
	if err != nil {
		logger.Log.Infof("Error beginning the transaction. Error: %s", err.Error())
		return nil, err
	}
	getMetaQuery := "SELECT id, user_id, version, type, metadata, data_oid from content where id = $1 and active is true"
	result := entities.ContentMetaExtended{}
	row := txWrite.QueryRow(ctx, getMetaQuery, contentID)
	if readErr := row.Scan(&result.ID, &result.UserID, &result.Version, &result.Type, &result.Metadata, &result.OID); readErr != nil {
		if errors.Is(readErr, pgx.ErrNoRows) {
			logger.Log.Info("No content found by the given ID")
			return nil, ErrContentNotFound
		}
		logger.Log.Infof("Error getting content meta. Error: %s", readErr.Error())
		return nil, readErr
	}
	if userID != result.UserID {
		logger.Log.Info("Trying to access another user's content.")
		return nil, ErrContentDoesntBelongsToThisUser
	}
	if version <= result.Version {
		logger.Log.Info("Outdated version.")
		return nil, ErrVersionIsOutdated
	}
	loWrite := txWrite.LargeObjects()
	oid, err := loWrite.Create(ctx, 0)
	if err != nil {
		logger.Log.Infof("Error opening blob. Error: %s", err.Error())
		return nil, err
	}
	obj, err := loWrite.Open(ctx, oid, pgx.LargeObjectModeRead|pgx.LargeObjectModeWrite)
	if err != nil {
		logger.Log.Infof("Error opening blob. Error: %s", err.Error())
		return nil, err
	}
	defer func(obj *pgx.LargeObject) {
		closeErr := obj.Close()
		if closeErr != nil {
			logger.Log.Error(closeErr.Error())
		}
	}(obj)
	var more = true
	var chunk []byte
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case chunk, more = <-contentChannel:
			if !more {
				break
			}
			loc, objTellErr := obj.Tell()
			if objTellErr != nil {
				logger.Log.Infof("Error in getting the current pointer location %s", objTellErr.Error())
			}
			bytesWritten, writeErr := obj.Write(chunk)
			if writeErr != nil {
				logger.Log.Infof("Error writing bytes to blob %s", writeErr.Error())
				return nil, writeErr
			}
			logger.Log.Debugf("Written %d byte to blob %d.", bytesWritten, oid)

			endLoc, objTellErr := obj.Tell()
			if objTellErr != nil {
				logger.Log.Infof("Error getting the pointer location after writing %s", objTellErr.Error())
			}
			logger.Log.Debugf("Written chunk %d of %d bytes from address %#v to address %#v of the blob %d", chunk, bytesWritten, loc, endLoc, oid)
		}
		if !more {
			break
		}
	}

	updateContentMetaQuery := "UPDATE content SET version=$1, data_oid=$2, metadata=$3 where id = $4"
	_, updateErr := txWrite.Exec(ctx, updateContentMetaQuery, version, oid, metadata, contentID)
	if updateErr != nil {
		txErr := txWrite.Rollback(ctx)
		if txErr != nil {
			return nil, txErr
		}
		logger.Log.Infof("Error updating record. Error: %s", updateErr.Error())
		return nil, updateErr
	}
	err = loWrite.Unlink(ctx, result.OID)
	if err != nil {
		logger.Log.Infof("Error unlinking blob. Error: %s", err.Error())
		return nil, err
	}
	err = txWrite.Commit(ctx)
	if err != nil {
		return nil, err
	}
	return &entities.ContentMeta{
		ID:       result.ID,
		UserID:   result.UserID,
		Version:  version,
		Type:     result.Type,
		Metadata: metadata,
	}, nil
}

// DeleteContent removes content by ID
func (c ContentRepository) DeleteContent(ctx context.Context, userID uint64, contentID string) error {
	txDelete, err := c.pool.Begin(ctx)
	if err != nil {
		return err
	}
	getMetaQuery := "SELECT id, user_id, version, type, metadata, data_oid, active from content where id = $1"
	result := entities.ContentMetaExtended{}
	var active bool
	row := txDelete.QueryRow(ctx, getMetaQuery, contentID)
	if readErr := row.Scan(&result.ID, &result.UserID, &result.Version, &result.Type, &result.Metadata, &result.OID, &active); readErr != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return readErr
	}
	if userID != result.UserID {
		return ErrContentDoesntBelongsToThisUser
	}
	if !active {
		return nil
	}
	updateMetaQuery := "UPDATE content SET active=false where id = $1"
	_, updateErr := txDelete.Exec(ctx, updateMetaQuery, contentID)
	if updateErr != nil {
		return updateErr
	}
	loWrite := txDelete.LargeObjects()
	err = loWrite.Unlink(ctx, result.OID)
	if err != nil {
		logger.Log.Infof("Error opening blob. Error: %s", err.Error())
		return err
	}
	err = txDelete.Commit(ctx)
	if err != nil {
		return err
	}
	return nil
}
