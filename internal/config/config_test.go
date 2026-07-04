package config

import "testing"

func TestLoadRequiresAPIKey(t *testing.T) {
	t.Setenv("STT_API_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing api key error")
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("STT_API_KEY", "test-key")
	t.Setenv("STT_BASE_URL", "http://localhost/v1")
	t.Setenv("STT_MODEL", "model")
	t.Setenv("STT_TIMEOUT", "5s")
	t.Setenv("STT_MAX_AUDIO_BYTES", "1234")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.APIKey != "test-key" || cfg.BaseURL != "http://localhost/v1" || cfg.Model != "model" || cfg.MaxAudioBytes != 1234 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
