package steps

import (
	"context"
	"testing"

	"spider-go/internal/core"
)

func TestNormalizeTrimsStrings(t *testing.T) {
	step := Normalize(NormalizeOptions{})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{
		"title": "  hello  ",
	})
	out, err := step(context.Background(), it)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if out.Fields["title"] != "hello" {
		t.Fatalf("string not trimmed: %q", out.Fields["title"])
	}
}

func TestNormalizeRemovesNil(t *testing.T) {
	step := Normalize(NormalizeOptions{})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{
		"price": nil,
		"title": "x",
	})
	out, _ := step(context.Background(), it)
	if _, exists := out.Fields["price"]; exists {
		t.Fatal("nil field must be removed")
	}
	if out.Fields["title"] != "x" {
		t.Fatal("other fields must be kept")
	}
}

func TestNormalizeNumberTypes(t *testing.T) {
	step := Normalize(NormalizeOptions{})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{
		"a": 42,
		"b": int32(7),
		"c": int64(9),
		"d": float32(1.5),
		"e": 2.5,
	})
	out, _ := step(context.Background(), it)
	for k, want := range map[string]float64{"a": 42, "b": 7, "c": 9, "d": 1.5, "e": 2.5} {
		if got := out.Fields[k].(float64); got != want {
			t.Fatalf("field %s: got %v, want %v", k, got, want)
		}
	}
}

func TestNormalizeCustomTransform(t *testing.T) {
	step := Normalize(NormalizeOptions{
		Transforms: map[string]Transform{
			"ozon": func(f map[string]any) map[string]any {
				if p, ok := f["price"].(float64); ok {
					f["price_rub"] = p * 100 // цена в копейках
				}
				return f
			},
		},
	})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 10.5})
	out, _ := step(context.Background(), it)
	if out.Fields["price_rub"] != 1050.0 {
		t.Fatalf("custom transform not applied: %v", out.Fields["price_rub"])
	}
	// Для другого источника трансформ не применяется.
	it2 := core.NewItem("avito", "ad", "1", "u", map[string]any{"price": 10.5})
	out2, _ := step(context.Background(), it2)
	if _, exists := out2.Fields["price_rub"]; exists {
		t.Fatal("transform must apply only to ozon")
	}
}
