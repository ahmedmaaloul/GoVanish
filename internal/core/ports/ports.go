package ports

import (
	"context"
	"io"

	"GoVanish/internal/core/domain"
)

// FileRepository defines the interface for metadata storage (Redis)
type FileRepository interface {
	Save(ctx context.Context, metadata *domain.FileMetadata, ttl int64) error
	Get(ctx context.Context, id string) (*domain.FileMetadata, error)
	Delete(ctx context.Context, id string) error
	// GetAll is optional, mainly for the cleaner if we iterate keys, but cleaner strategy creates a dilemma.
	// We might just iterate disk files and check existence in Redis.
	// So we need a simple Exists check.
	Exists(ctx context.Context, id string) (bool, error)
}

// StorageService defines the interface for physical file storage
type StorageService interface {
	UploadStream(reader io.Reader, filename string) (string, error) // Returns full path
	GetFileStream(filename string) (io.ReadCloser, error)
	DeleteFile(filename string) error
	ListFiles() ([]string, error) // For Garbage Collector
}
