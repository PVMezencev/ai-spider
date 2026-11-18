package python

import (
	"encoding/json"
	"fmt"
)

// Request — запрос к Python-процессу (JSON Lines по stdin).
type Request struct {
	ID   int            `json:"id"`
	Call string         `json:"call,omitempty"` // "mod.func"
	Args map[string]any `json:"args,omitempty"`
	Ping bool           `json:"ping,omitempty"`
}

// Response — ответ Python-процесса (JSON Lines по stdout).
type Response struct {
	ID     int            `json:"id"`
	Result any            `json:"result,omitempty"`
	Error  string         `json:"error,omitempty"`
	Pong   bool           `json:"pong,omitempty"`
}

// Encode serializes запрос в JSON-строку (одна строка).
func (r Request) Encode() ([]byte, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("python: encode request: %w", err)
	}
	return append(data, '\n'), nil
}

// DecodeResponse разбирает JSON-строку ответа.
func DecodeResponse(line []byte) (Response, error) {
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return resp, fmt.Errorf("python: decode response: %w", err)
	}
	if resp.ID == 0 {
		return resp, fmt.Errorf("python: response without id")
	}
	return resp, nil
}

// IsError — есть ли ошибка в ответе.
func (r Response) IsError() bool { return r.Error != "" }
