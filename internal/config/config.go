package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	APIKey        string
	BaseURL       string
	Model         string
	Timeout       time.Duration
	MaxAudioBytes int64
}

func Load() (Config, error) {
	cfg := Config{
		APIKey:        os.Getenv("STT_API_KEY"),
		BaseURL:       envOrDefault("STT_BASE_URL", "https://api.groq.com/openai/v1"),
		Model:         envOrDefault("STT_MODEL", "whisper-large-v3"),
		Timeout:       60 * time.Second,
		MaxAudioBytes: 25 * 1024 * 1024,
	}
	if cfg.APIKey == "" {
		return Config{}, fmt.Errorf("STT_API_KEY is required")
	}
	if value := os.Getenv("STT_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid STT_TIMEOUT: %w", err)
		}
		cfg.Timeout = parsed
	}
	if value := os.Getenv("STT_MAX_AUDIO_BYTES"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed <= 0 {
			return Config{}, fmt.Errorf("invalid STT_MAX_AUDIO_BYTES")
		}
		cfg.MaxAudioBytes = parsed
	}
	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
