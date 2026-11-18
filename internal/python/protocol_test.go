package python

import (
	"encoding/json"
	"testing"
)

func TestRequestEncode(t *testing.T) {
	req := Request{ID: 1, Call: "mod.func", Args: map[string]any{"x": 1}}
	data, err := req.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if data[len(data)-1] != '\n' {
		t.Fatal("must end with newline")
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if decoded["id"] != float64(1) || decoded["call"] != "mod.func" {
		t.Fatalf("bad encoding: %v", decoded)
	}
}

func TestDecodeResponse(t *testing.T) {
	cases := []struct {
		name    string
		line    string
		wantErr bool
	}{
		{"result", `{"id":1,"result":{"a":1}}`, false},
		{"error", `{"id":2,"error":"boom"}`, false},
		{"pong", `{"id":3,"pong":true}`, false},
		{"no id", `{"result":1}`, true},
		{"bad json", `{bad`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := DecodeResponse([]byte(tc.line))
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.wantErr && resp.ID == 0 {
				t.Fatal("id must be set")
			}
		})
	}
}

func TestResponseIsError(t *testing.T) {
	if (Response{ID: 1, Error: "boom"}).IsError() != true {
		t.Fatal("error response must be error")
	}
	if (Response{ID: 1, Result: "ok"}).IsError() != false {
		t.Fatal("result response must not be error")
	}
}
