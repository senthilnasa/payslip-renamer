package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	Port               int
	MaxUploadSize      int64
	MaxProcessingTime  int
}

func Load() *Config {
	cfg := &Config{
		Port:              8080,
		MaxUploadSize:     500 * 1024 * 1024, // 500MB
		MaxProcessingTime: 300,                // 5 minutes
	}

	if portStr := os.Getenv("PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.Port = port
		}
	}

	if maxUploadStr := os.Getenv("MAX_UPLOAD_SIZE"); maxUploadStr != "" {
		if maxUpload, err := strconv.ParseInt(maxUploadStr, 10, 64); err == nil {
			cfg.MaxUploadSize = maxUpload
		}
	}

	if maxTimeStr := os.Getenv("MAX_PROCESSING_TIME"); maxTimeStr != "" {
		if maxTime, err := strconv.Atoi(maxTimeStr); err == nil {
			cfg.MaxProcessingTime = maxTime
		}
	}

	log.Printf("Configuration loaded: PORT=%d MAX_UPLOAD_SIZE=%d MAX_PROCESSING_TIME=%d", cfg.Port, cfg.MaxUploadSize, cfg.MaxProcessingTime)

	return cfg
}
