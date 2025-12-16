package services

import (
	"context"
	"fmt"
	"io"
	"time"

	"GoVanish/internal/core/domain"
	"GoVanish/internal/core/ports"

	"github.com/google/uuid"
)

type FileService struct {
	repo    ports.FileRepository
	storage ports.StorageService
}

func NewFileService(repo ports.FileRepository, storage ports.StorageService) *FileService {
	return &FileService{
		repo:    repo,
		storage: storage,
	}
}

func (s *FileService) Upload(ctx context.Context, reader io.Reader, originalName string, size int64) (*domain.FileMetadata, error) {
	id := uuid.New().String()
	// Use ID as filename to avoid collisions and directory traversal issues
	storedName := id

	// Stream to storage
	path, err := s.storage.UploadStream(reader, storedName)
	if err != nil {
		return nil, err
	}

	metadata := &domain.FileMetadata{
		ID:           id,
		OriginalName: originalName,
		StoredName:   storedName, // Just the filename
		Size:         size,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(10 * time.Minute),
	}

	// Save metadata to Redis with 10 min TTL
	if err := s.repo.Save(ctx, metadata, 10); err != nil {
		// Cleanup file if metadata save fails
		_ = s.storage.DeleteFile(path)
		return nil, err
	}

	return metadata, nil
}

func (s *FileService) Download(ctx context.Context, id string) (*domain.FileMetadata, io.ReadCloser, error) {
	// 1. Get Metadata
	metadata, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	// 2. Delete from Redis IMMEDIATELY
	if err := s.repo.Delete(ctx, id); err != nil {
		return nil, nil, fmt.Errorf("failed to burn file: %w", err)
	}

	// 3. Get stream
	stream, err := s.storage.GetFileStream(metadata.StoredName)
	if err != nil {
		return nil, nil, err
	}

	return metadata, stream, nil
}

func (s *FileService) DeleteFileFromDisk(filename string) error {
	return s.storage.DeleteFile(filename)
}
