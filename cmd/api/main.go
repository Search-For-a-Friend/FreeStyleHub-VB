package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"audio-merge-api/internal/ffmpeg"
	"audio-merge-api/internal/api"
	"audio-merge-api/internal/service"
	"audio-merge-api/internal/storage"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Audio Merge API")

	port := getEnv("PORT", "8080")
	addr := ":" + port
	maxUploadSize := int64(500 * 1024 * 1024) // 500MB default
	storageDir := getEnv("STORAGE_DIR", "tmp\\audio-merge")
	ffmpegTimeout := getEnv("FFMPEG_TIMEOUT", "5m")

	timeout, err := time.ParseDuration(ffmpegTimeout)
	if err != nil {
		log.Printf("Invalid timeout format, using default 5m: %v", err)
		timeout = 5 * time.Minute
	}

	storage := storage.NewLocalStorage(storageDir)
	ffmpegRunner := ffmpeg.NewFFmpegRunner(timeout)
	mergeService := service.NewMergeService(storage, ffmpegRunner)
	mergeHandler := api.NewMergeHandler(mergeService, maxUploadSize)

	router := api.NewRouter(mergeHandler)
	server := api.NewServer(addr, router)

	log.Printf("Server listening on %s", addr)
	log.Printf("Storage directory: %s", storageDir)
	log.Printf("Max upload size: %d bytes", maxUploadSize)
	log.Printf("FFmpeg timeout: %v", timeout)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
