package plugin

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Handler func(json.RawMessage) (any, error)

type RPC struct {
	reader   *bufio.Scanner
	writer   io.Writer
	writeMu  sync.Mutex
	handlers map[string]Handler
}

func NewRPC(input io.Reader, output io.Writer) *RPC {
	s := bufio.NewScanner(input)
	s.Buffer(make([]byte, 0, 64*1024), 64*1024*1024)
	return &RPC{reader: s, writer: output, handlers: map[string]Handler{}}
}

func (r *RPC) Handle(method string, handler Handler) {
	r.handlers[method] = handler
}

func (r *RPC) Listen() error {
	for r.reader.Scan() {
		line := make([]byte, len(r.reader.Bytes()))
		copy(line, r.reader.Bytes())
		if len(line) == 0 {
			continue
		}
		go r.handleLine(line)
	}
	return r.reader.Err()
}

func (r *RPC) handleLine(line []byte) {
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		_ = r.write(Response{JSONRPC: "2.0", ID: "", Error: &Error{Code: -32700, Message: "parse error"}})
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		_ = r.write(Response{JSONRPC: "2.0", ID: req.ID, Error: &Error{Code: -32600, Message: "invalid request"}})
		return
	}
	handler, ok := r.handlers[req.Method]
	if !ok {
		_ = r.write(Response{JSONRPC: "2.0", ID: req.ID, Error: &Error{Code: -32601, Message: "method not found"}})
		return
	}
	result, err := handler(req.Params)
	if err != nil {
		_ = r.write(Response{JSONRPC: "2.0", ID: req.ID, Error: &Error{Code: -32603, Message: err.Error()}})
		return
	}
	if req.ID == "" {
		return
	}
	_ = r.write(Response{JSONRPC: "2.0", ID: req.ID, Result: result})
}

func (r *RPC) write(resp Response) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	_, err = fmt.Fprintf(r.writer, "%s\n", data)
	return err
}
