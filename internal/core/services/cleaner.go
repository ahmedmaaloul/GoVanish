package services

import (
	"context"
	"log"
	"time"

	"GoVanish/internal/core/ports"
)

type GarbageCollector struct {
	repo    ports.FileRepository
	storage ports.StorageService
}

func NewGarbageCollector(repo ports.FileRepository, storage ports.StorageService) *GarbageCollector {
	return &GarbageCollector{
		repo:    repo,
		storage: storage,
	}
}

func (gc *GarbageCollector) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			gc.Run()
		}
	}()
}

func (gc *GarbageCollector) Run() {
	// 1. List all files on disk
	files, err := gc.storage.ListFiles()
	if err != nil {
		log.Printf("GC: failed to list files: %v", err)
		return
	}

	for _, filename := range files {
		// filename is UUID usually
		exists, err := gc.repo.Exists(context.Background(), filename)
		if err != nil {
			log.Printf("GC: failed to check existence for %s: %v", filename, err)
			continue
		}

		if !exists {
			// Expired or invalid, delete it
			log.Printf("GC: deleting expired file %s", filename)
			if err := gc.storage.DeleteFile(filename); err != nil {
				log.Printf("GC: failed to delete file %s: %v", filename, err)
			}
		}
	}
}
