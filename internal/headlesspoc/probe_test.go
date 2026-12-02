//go:build headlesspoc

package headlesspoc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestSyntheticLedger(t *testing.T) {
	dir := t.TempDir()
	for _, phase := range []string{"cancel", "upload", "verify", "verify"} {
		if err := Run(t.Context(), dir, phase); err != nil {
			t.Fatalf("%s: %v", phase, err)
		}
	}
	if staged, err := filepath.Glob(filepath.Join(dir, "stage-*")); err != nil || len(staged) != 0 {
		t.Fatalf("staging leftovers: %v, %v", staged, err)
	}
	if err := os.Remove(filepath.Join(dir, "synthetic.db")); err != nil {
		t.Fatalf("remove closed ledger: %v", err)
	}
}

func TestInterruptedLedgerReopen(t *testing.T) {
	dir := t.TempDir()
	for _, phase := range []string{"seed-interrupted", "recover", "recover"} {
		if err := Run(t.Context(), dir, phase); err != nil {
			t.Fatalf("%s: %v", phase, err)
		}
	}
}

func TestConcurrentEntry(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Run(ctx, dir, "cancel"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled entry: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "synthetic.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled entry touched the ledger: %v", err)
	}

	first := &startupContext{Context: t.Context(), entered: make(chan struct{}), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- Run(first, dir, "cancel") }()
	select {
	case <-first.entered:
	case <-time.After(5 * time.Second):
		close(first.release)
		t.Fatal("first entry did not reach initialization")
	}
	if err := Run(t.Context(), dir, "cancel"); !errors.Is(err, ErrBusy) {
		t.Errorf("overlapping entry: %v, want ErrBusy", err)
	}
	close(first.release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("first entry: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("first entry did not finish")
	}
	if err := Run(t.Context(), dir, "upload"); err != nil {
		t.Fatalf("entry after owner release: %v", err)
	}
}

// Run checks cancellation after taking ownership and before opening SQLite.
type startupContext struct {
	context.Context
	once             sync.Once
	entered, release chan struct{}
}

func (c *startupContext) Err() error {
	c.once.Do(func() {
		close(c.entered)
		<-c.release
	})
	return c.Context.Err()
}
