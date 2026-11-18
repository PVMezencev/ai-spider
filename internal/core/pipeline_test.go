package core

import (
	"context"
	"errors"
	"testing"
)

func TestPipelineAllPass(t *testing.T) {
	p := NewPipeline(nil,
		func(ctx context.Context, it Item) (Item, error) { it.Type = "t1"; return it, nil },
		func(ctx context.Context, it Item) (Item, error) { it.Type += "2"; return it, nil },
	)
	res := p.Process(context.Background(), []Item{NewItem("s", "x", "1", "u", nil)})
	if res.Stored != 1 || len(res.Errors) != 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestPipelineStepFailureSkipsItemOnly(t *testing.T) {
	failSecond := func(ctx context.Context, it Item) (Item, error) {
		if it.ID == "2" {
			return it, errors.New("boom")
		}
		return it, nil
	}
	p := NewPipeline(nil, failSecond)
	res := p.Process(context.Background(), []Item{
		NewItem("s", "x", "1", "u", nil),
		NewItem("s", "x", "2", "u", nil),
		NewItem("s", "x", "3", "u", nil),
	})
	if res.Stored != 2 {
		t.Fatalf("expected 2 stored, got %d", res.Stored)
	}
	if len(res.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d", len(res.Errors))
	}
}

func TestPipelineEmptySteps(t *testing.T) {
	p := NewPipeline(nil)
	res := p.Process(context.Background(), []Item{NewItem("s", "x", "1", "u", nil)})
	if res.Stored != 1 {
		t.Fatalf("item must pass with no steps: %+v", res)
	}
}

func TestPipelineContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	step := func(ctx context.Context, it Item) (Item, error) {
		if ctx.Err() != nil {
			return it, ctx.Err()
		}
		return it, nil
	}
	p := NewPipeline(nil, step)
	res := p.Process(ctx, []Item{NewItem("s", "x", "1", "u", nil)})
	if res.Stored != 0 || len(res.Errors) != 1 {
		t.Fatalf("canceled ctx must fail the item: %+v", res)
	}
}
