package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/auxitalk/plugin-stt/internal/stt"
)

type STTClient interface {
	Health(context.Context) error
	Transcribe(context.Context, stt.TranscribeInput) (stt.TranscribeOutput, error)
}

type Runtime struct {
	rpc     *RPC
	logs    io.Writer
	client  STTClient
	timeout time.Duration
}

func NewRuntime(input io.Reader, output io.Writer, logs io.Writer, client STTClient, timeout time.Duration) *Runtime {
	r := &Runtime{
		rpc:     NewRPC(input, output),
		logs:    logs,
		client:  client,
		timeout: timeout,
	}
	r.registerHandlers()
	return r
}

func (r *Runtime) Listen() error {
	fmt.Fprintln(r.logs, "[plugin-stt] ready")
	return r.rpc.Listen()
}

func (r *Runtime) registerHandlers() {
	r.rpc.Handle("plugin.handshake", r.handshake)
	r.rpc.Handle("plugin.start", r.start)
	r.rpc.Handle("plugin.stop", r.stop)
	r.rpc.Handle("plugin.health", r.health)
	r.rpc.Handle("capability.call", r.capabilityCall)
}

func (r *Runtime) handshake(_ json.RawMessage) (any, error) {
	return map[string]any{
		"pluginId":        "stt",
		"protocolVersion": "0.1",
		"capabilities":    []string{"stt.transcribe"},
	}, nil
}

func (r *Runtime) start(_ json.RawMessage) (any, error) {
	fmt.Fprintln(r.logs, "[plugin-stt] started")
	return map[string]any{"started": true}, nil
}

func (r *Runtime) stop(_ json.RawMessage) (any, error) {
	fmt.Fprintln(r.logs, "[plugin-stt] stopped")
	return map[string]any{"stopped": true}, nil
}

func (r *Runtime) health(_ json.RawMessage) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	if err := r.client.Health(ctx); err != nil {
		return map[string]any{"ok": false, "pluginId": "stt"}, err
	}
	return map[string]any{"ok": true, "pluginId": "stt"}, nil
}

func (r *Runtime) capabilityCall(params json.RawMessage) (any, error) {
	var req struct {
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, err
	}
	if req.Name != "stt.transcribe" {
		return nil, fmt.Errorf("capability not found: %s", req.Name)
	}
	var input stt.TranscribeInput
	if err := json.Unmarshal(req.Input, &input); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	started := time.Now()
	out, err := r.client.Transcribe(ctx, input)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(r.logs, "[plugin-stt] transcribed duration=%s language=%s\n", time.Since(started), out.Language)
	return out, nil
}
