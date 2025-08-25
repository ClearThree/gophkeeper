// Package entities contains common data models for client and server
package entities

import pb "github.com/clearthree/gophkeeper/internal/grpc/proto"

// ContentMeta represents metadata for a content entry in the system
// This struct contains all necessary information to identify and manage content
type ContentMeta struct {
	// Unique identifier for the content entry
	ID string `json:"id" db:"id"`

	// Additional information or description about the content
	Metadata string `json:"metadata" db:"metadata"`

	// Identifier of the user who owns this content
	UserID uint64 `json:"user_id" db:"user_id"`

	// Version number of the content entry
	// Used for version control and conflict resolution
	Version uint32 `json:"version" db:"version"`

	// Type of the content (text, binary, etc.)
	Type pb.ContentType `json:"type" db:"type"`
}

// ContentMetaExtended extends the basic ContentMeta struct
// with additional fields required for specific operations
type ContentMetaExtended struct {
	// Embeds all fields from ContentMeta
	ContentMeta

	// Object identifier used for internal system operations
	OID uint32 `json:"oid" db:"oid"`
}
