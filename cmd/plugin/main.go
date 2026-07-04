package main

import (
	"fmt"
	"os"

	"github.com/auxitalk/plugin-stt/internal/config"
	"github.com/auxitalk/plugin-stt/internal/plugin"
	"github.com/auxitalk/plugin-stt/internal/stt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[plugin-stt] config error: %v\n", err)
		os.Exit(1)
	}
	client := stt.NewClient(stt.Config{
		APIKey:        cfg.APIKey,
		BaseURL:       cfg.BaseURL,
		Model:         cfg.Model,
		Timeout:       cfg.Timeout,
		MaxAudioBytes: cfg.MaxAudioBytes,
	})
	runtime := plugin.NewRuntime(os.Stdin, os.Stdout, os.Stderr, client, cfg.Timeout)
	if err := runtime.Listen(); err != nil {
		fmt.Fprintf(os.Stderr, "[plugin-stt] error: %v\n", err)
		os.Exit(1)
	}
}
