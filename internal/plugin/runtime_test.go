package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/auxitalk/plugin-stt/internal/stt"
)

type fakeSTT struct {
	healthErr error
	input     stt.TranscribeInput
}

func (f *fakeSTT) Health(ctx context.Context) error { return f.healthErr }
func (f *fakeSTT) Transcribe(ctx context.Context, input stt.TranscribeInput) (stt.TranscribeOutput, error) {
	f.input = input
	return stt.TranscribeOutput{Text: "hello", Language: "en"}, nil
}

func TestRuntimeCapabilityTranscribe(t *testing.T) {
	fake := &fakeSTT{}
	runtime := NewRuntime(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, fake, time.Second)
	input, _ := json.Marshal(stt.TranscribeInput{AudioURL: "data:audio/wav;base64,AAAA", Language: "en"})
	params, _ := json.Marshal(struct {
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	}{Name: "stt.transcribe", Input: input})
	result, err := runtime.capabilityCall(params)
	if err != nil {
		t.Fatalf("capability call: %v", err)
	}
	out := result.(stt.TranscribeOutput)
	if out.Text != "hello" || fake.input.Language != "en" {
		t.Fatalf("unexpected output/input: out=%+v input=%+v", out, fake.input)
	}
}

func TestRuntimeHealthPropagatesError(t *testing.T) {
	runtime := NewRuntime(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, &fakeSTT{healthErr: errors.New("down")}, time.Second)
	_, err := runtime.health(nil)
	if err == nil || !strings.Contains(err.Error(), "down") {
		t.Fatalf("expected health error, got %v", err)
	}
}

func TestRuntimeRejectsUnknownCapability(t *testing.T) {
	runtime := NewRuntime(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, &fakeSTT{}, time.Second)
	params, _ := json.Marshal(map[string]any{"name": "stt.unknown", "input": map[string]any{}})
	_, err := runtime.capabilityCall(params)
	if err == nil || !strings.Contains(err.Error(), "capability not found") {
		t.Fatalf("expected capability error, got %v", err)
	}
}
