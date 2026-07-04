package stt

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
)

type Client struct {
	cfg        Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	return &Client{cfg: cfg, httpClient: &http.Client{Timeout: cfg.Timeout}}
}

func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.cfg.BaseURL, "/")+"/models", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("health check failed status %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return nil
}

func (c *Client) Transcribe(ctx context.Context, input TranscribeInput) (TranscribeOutput, error) {
	if strings.TrimSpace(input.AudioURL) == "" {
		return TranscribeOutput{}, fmt.Errorf("audio_url is required")
	}
	audio, filename, contentType, err := c.loadAudio(ctx, input.AudioURL)
	if err != nil {
		return TranscribeOutput{}, err
	}
	if int64(len(audio)) > c.cfg.MaxAudioBytes {
		return TranscribeOutput{}, fmt.Errorf("audio exceeds max size")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("model", c.cfg.Model); err != nil {
		return TranscribeOutput{}, err
	}
	if input.Language != "" {
		_ = writer.WriteField("language", input.Language)
	}
	if input.Prompt != "" {
		_ = writer.WriteField("prompt", input.Prompt)
	}
	if input.Temperature != nil {
		_ = writer.WriteField("temperature", fmt.Sprintf("%g", *input.Temperature))
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return TranscribeOutput{}, err
	}
	if _, err := part.Write(audio); err != nil {
		return TranscribeOutput{}, err
	}
	if err := writer.Close(); err != nil {
		return TranscribeOutput{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.BaseURL, "/")+"/audio/transcriptions", &body)
	if err != nil {
		return TranscribeOutput{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return TranscribeOutput{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return TranscribeOutput{}, fmt.Errorf("stt api returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var out TranscribeOutput
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return TranscribeOutput{}, err
	}
	if strings.TrimSpace(out.Text) == "" {
		return TranscribeOutput{}, fmt.Errorf("stt api returned empty text")
	}
	return out, nil
}

func (c *Client) loadAudio(ctx context.Context, source string) ([]byte, string, string, error) {
	if strings.HasPrefix(source, "data:") {
		return decodeDataURL(source)
	}
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return c.downloadAudio(ctx, source)
	}
	return nil, "", "", fmt.Errorf("unsupported audio_url scheme")
}

func (c *Client) downloadAudio(ctx context.Context, url string) ([]byte, string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", "", fmt.Errorf("audio download returned status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, c.cfg.MaxAudioBytes+1))
	if err != nil {
		return nil, "", "", err
	}
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return data, "audio.bin", contentType, nil
}

func decodeDataURL(source string) ([]byte, string, string, error) {
	parts := strings.SplitN(source, ",", 2)
	if len(parts) != 2 || !strings.Contains(parts[0], ";base64") {
		return nil, "", "", fmt.Errorf("invalid base64 data url")
	}
	contentType := strings.TrimPrefix(strings.TrimSuffix(parts[0], ";base64"), "data:")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	data, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, "", "", err
	}
	return data, "audio.bin", contentType, nil
}
