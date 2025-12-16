package domain

import (
	"time"
)

// FileMetadata represents the metadata of an uploaded file
type FileMetadata struct {
	ID           string    `json:"id" redis:"id"`
	OriginalName string    `json:"original_name" redis:"original_name"`
	StoredName   string    `json:"stored_name" redis:"stored_name"` // Actual filename on disk
	Size         int64     `json:"size" redis:"size"`
	CreatedAt    time.Time `json:"created_at" redis:"created_at"`
	ExpiresAt    time.Time `json:"expires_at" redis:"expires_at"` // Helper for frontend display, logic relies on Redis TTL
}
