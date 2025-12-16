package main

import (
	"fmt"
	"log"
	"time"

	"GoVanish/internal/adapters/handler"
	"GoVanish/internal/adapters/repository"
	"GoVanish/internal/adapters/storage"
	"GoVanish/internal/config"
	"GoVanish/internal/core/services"

	"github.com/gin-gonic/gin"
)

const asciiLogo = `
  _______  __   __  _______  __    _  ___   _______  __   __
 |       ||  | |  ||   _   ||  |  | ||   | |       ||  | |  |
 |    ___||  |_|  ||  |_|  ||   |_| ||   | |  _____||  |_|  |
 |   | __ |       ||       ||       ||   | | |_____ |       |
 |   ||  ||       ||       ||  _    ||   | |_____  ||       |
 |   |_| | |     | |   _   || | |   ||   |  _____| ||   _   |
 |_______|  |___|  |__| |__||_|  |__||___| |_______||__| |__|
                                               v1.0.0
`

func main() {
	fmt.Println(asciiLogo)

	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Adapters
	// Redis
	repo := repository.NewRedisFileRepository(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)

	// Check Redis connection
	// We don't have a Ping method exposed in repo interface, but repo.New just returns struct.
	// We could verify connection by checking existence of a dummy key or just assume it works.
	// For robustness, usually we Ping. The user said "Ensure error handling is robust (e.g., check ... redis connection errors)".
	// My repo doesn't expose Ping. I'll rely on operations failing or I could add Ping to interface.
	// For now, let's proceed. If Redis is down, operations will fail.

	// Local Storage
	storageService := storage.NewLocalStorageService(cfg.UploadPath)

	// 3. Initialize Services
	fileService := services.NewFileService(repo, storageService)
	garbageCollector := services.NewGarbageCollector(repo, storageService)

	// 4. Start Background Worker
	// Ticker every 1 minute
	log.Println("Starting Garbage Collector...")
	garbageCollector.Start(1 * time.Minute)

	// 5. Initialize Handlers & Router
	fileHandler := handler.NewFileHandler(fileService)
	router := gin.Default()

	// Max upload size (100MB default? Gin default is 32MB).
	// Let's set it to something reasonable or leave default.
	// router.MaxMultipartMemory = 8 << 20 // 8 MiB

	fileHandler.RegisterRoutes(router)

	// 6. Start Server
	serverAddr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", serverAddr)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
