package steps

import (
	"context"
	"testing"

	"spider-go/internal/core"
)

func TestValidateValid(t *testing.T) {
	step := Validate(ValidateOptions{})
	it := core.NewItem("ozon", "product", "123", "https://example.com/123", nil)
	out, err := step(context.Background(), it)
	if err != nil {
		t.Fatalf("valid item rejected: %v", err)
	}
	if out.Source != "ozon" || out.ID != "123" {
		t.Fatalf("item mutated: %+v", out)
	}
}

func TestValidateEmptyURLAllowed(t *testing.T) {
	step := Validate(ValidateOptions{})
	it := core.NewItem("ozon", "product", "123", "", nil)
	if _, err := step(context.Background(), it); err != nil {
		t.Fatalf("empty URL must be allowed: %v", err)
	}
}

func TestValidateInvalidItems(t *testing.T) {
	step := Validate(ValidateOptions{})
	cases := []struct {
		name string
		item core.Item
	}{
		{"empty source", core.NewItem("", "product", "1", "https://x.com", nil)},
		{"empty type", core.NewItem("ozon", "", "1", "https://x.com", nil)},
		{"empty id", core.NewItem("ozon", "product", "", "https://x.com", nil)},
		{"bad url", core.NewItem("ozon", "product", "1", "not a url", nil)},
		{"url without host", core.NewItem("ozon", "product", "1", "localhost:8080", nil)},
	}
	for _, tc := range cases {
		if _, err := step(context.Background(), tc.item); err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
	}
}

func TestValidateRawSizeLimit(t *testing.T) {
	step := Validate(ValidateOptions{MaxRawSize: 10})
	it := core.NewItem("ozon", "product", "1", "https://x.com", nil)
	it.Raw = make([]byte, 11)
	if _, err := step(context.Background(), it); err == nil {
		t.Fatal("expected error for oversized raw")
	}
	it.Raw = make([]byte, 10)
	if _, err := step(context.Background(), it); err != nil {
		t.Fatalf("exact limit must pass: %v", err)
	}
}
