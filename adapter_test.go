package tflogadapter

import (
	"context"
	"log/slog"
	"testing"
)

func TestNew(t *testing.T) {
	ctx := context.Background()
	logger := New(ctx)
	if logger == nil {
		t.Fatal("expected logger to not be nil")
	}
	if _, ok := any(logger).(*slog.Logger); !ok {
		t.Errorf("expected logger to be *slog.Logger, got %T", logger)
	}
}

func TestAdapter_Enabled(t *testing.T) {
	ctx := context.Background()
	adapter := &Adapter{ctx: ctx}

	// tflog adapter should accept all levels since tflog handles filtering
	levels := []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError}
	for _, level := range levels {
		if !adapter.Enabled(ctx, level) {
			t.Errorf("expected Enabled to return true for level %v", level)
		}
	}
}

func TestAdapter_WithAttrs(t *testing.T) {
	ctx := context.Background()
	adapter := &Adapter{ctx: ctx}

	attrs := []slog.Attr{
		slog.String("key1", "value1"),
		slog.Int("key2", 42),
	}

	newHandler := adapter.WithAttrs(attrs)
	if newHandler != adapter {
		t.Error("WithAttrs should return the same adapter")
	}
}

func TestAdapter_WithGroup(t *testing.T) {
	ctx := context.Background()
	adapter := &Adapter{ctx: ctx}

	newHandler := adapter.WithGroup("test-group")
	if newHandler != adapter {
		t.Error("WithGroup should return the same adapter")
	}
}
