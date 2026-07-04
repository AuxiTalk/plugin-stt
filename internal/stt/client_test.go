package stt

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientTranscribesDataURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audio/transcriptions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatal("missing auth header")
		}
		reader, err := r.MultipartReader()
		if err != nil {
			t.Fatalf("multipart reader: %v", err)
		}
		fields := map[string]string{}
		var fileSeen bool
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("next part: %v", err)
			}
			data, _ := io.ReadAll(part)
			if part.FormName() == "file" {
				fileSeen = true
				if string(data) != "audio" {
					t.Fatalf("unexpected audio payload: %q", string(data))
				}
			} else {
				fields[part.FormName()] = string(data)
			}
		}
		if !fileSeen || fields["model"] != "whisper-large-v3" || fields["language"] != "pt" {
			t.Fatalf("unexpected multipart fields: file=%v fields=%+v", fileSeen, fields)
		}
		_ = json.NewEncoder(w).Encode(TranscribeOutput{Text: "olá mundo", Language: "pt", Duration: 1.2})
	}))
	defer server.Close()

	client := NewClient(Config{APIKey: "test-key", BaseURL: server.URL, Model: "whisper-large-v3", Timeout: time.Second, MaxAudioBytes: 1024})
	source := "data:audio/ogg;base64," + base64.StdEncoding.EncodeToString([]byte("audio"))
	out, err := client.Transcribe(context.Background(), TranscribeInput{AudioURL: source, Language: "pt"})
	if err != nil {
		t.Fatalf("transcribe: %v", err)
	}
	if out.Text != "olá mundo" || out.Language != "pt" {
		t.Fatalf("unexpected output: %+v", out)
	}
}

func TestClientTranscribesDownloadedAudio(t *testing.T) {
	audioServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Write([]byte("audio"))
	}))
	defer audioServer.Close()

	sttServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, err := r.FormFile("file"); err != nil {
			t.Fatalf("expected file upload: %v", err)
		}
		_ = multipart.ErrMessageTooLarge
		_ = json.NewEncoder(w).Encode(TranscribeOutput{Text: "download ok"})
	}))
	defer sttServer.Close()

	client := NewClient(Config{APIKey: "test-key", BaseURL: sttServer.URL, Model: "whisper", Timeout: time.Second, MaxAudioBytes: 1024})
	out, err := client.Transcribe(context.Background(), TranscribeInput{AudioURL: audioServer.URL})
	if err != nil {
		t.Fatalf("transcribe: %v", err)
	}
	if out.Text != "download ok" {
		t.Fatalf("unexpected output: %+v", out)
	}
}

func TestClientRejectsUnsupportedAudioScheme(t *testing.T) {
	client := NewClient(Config{APIKey: "test-key", BaseURL: "http://example.com", Model: "whisper", Timeout: time.Second, MaxAudioBytes: 1024})
	_, err := client.Transcribe(context.Background(), TranscribeInput{AudioURL: "file:///tmp/audio.wav"})
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("expected unsupported scheme error, got %v", err)
	}
}

func TestClientRejectsOversizedAudio(t *testing.T) {
	client := NewClient(Config{APIKey: "test-key", BaseURL: "http://example.com", Model: "whisper", Timeout: time.Second, MaxAudioBytes: 1})
	source := "data:audio/ogg;base64," + base64.StdEncoding.EncodeToString([]byte("audio"))
	_, err := client.Transcribe(context.Background(), TranscribeInput{AudioURL: source})
	if err == nil || !strings.Contains(err.Error(), "max size") {
		t.Fatalf("expected max size error, got %v", err)
	}
}
