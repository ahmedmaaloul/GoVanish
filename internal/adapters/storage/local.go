package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type LocalStorageService struct {
	uploadPath string
}

func NewLocalStorageService(uploadPath string) *LocalStorageService {
	// Ensure upload directory exists
	if _, err := os.Stat(uploadPath); os.IsNotExist(err) {
		_ = os.MkdirAll(uploadPath, 0755)
	}
	return &LocalStorageService{uploadPath: uploadPath}
}

func (s *LocalStorageService) UploadStream(reader io.Reader, filename string) (string, error) {
	fullPath := filepath.Join(s.uploadPath, filename)

	out, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file on disk: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, reader)
	if err != nil {
		return "", fmt.Errorf("failed to stream file to disk: %w", err)
	}

	return fullPath, nil
}

func (s *LocalStorageService) GetFileStream(filename string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.uploadPath, filename)
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file from disk: %w", err)
	}
	return file, nil
}

func (s *LocalStorageService) DeleteFile(filename string) error {
	fullPath := filepath.Join(s.uploadPath, filename)
	err := os.Remove(fullPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file from disk: %w", err)
	}
	return nil
}

func (s *LocalStorageService) ListFiles() ([]string, error) {
	var files []string
	entries, err := os.ReadDir(s.uploadPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}
