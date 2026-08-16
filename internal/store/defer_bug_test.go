package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestRoutineSourceReleasesTheNextOpenOnlyAfterClose(t *testing.T) {
	source := store.NewMemoryRoutineSource(nil)
	first, err := source.Open(context.Background(), "2026-08-15")
	if err != nil {
		t.Fatalf("open first document: %v", err)
	}
	if _, err := source.Open(context.Background(), "2026-08-16"); !errors.Is(err, store.ErrRoutineDocumentOpen) {
		t.Fatalf("second open error = %v, want active document error", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first document: %v", err)
	}
	second, err := source.Open(context.Background(), "2026-08-16")
	if err != nil {
		t.Fatalf("open after close: %v", err)
	}
	_ = second.Close()
}
