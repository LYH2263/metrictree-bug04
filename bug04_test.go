package metrictree_test

import (
	"context"
	"errors"
	"testing"

	mt "github.com/LYH2263/go-metrictree"
)

func TestBug04_AttachDuplicateReject(t *testing.T) {
	tr := newTree(t)
	ctx := context.Background()
	if err := tr.Attach(ctx, "/svc/a", "/", map[string]float64{"requests": 1}); err != nil {
		t.Fatal(err)
	}
	err := tr.Attach(ctx, "/svc/a", "/", map[string]float64{"requests": 2})
	if err == nil {
		t.Fatal("want err")
	}
	if !errors.Is(err, mt.ErrDuplicate) {
		t.Fatalf("got %v", err)
	}
}
