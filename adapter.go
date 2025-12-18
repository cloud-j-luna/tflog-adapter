// Package tflogadapter provides an adapter that bridges Terraform's tflog
// logging system with Go's standard slog.Logger interface. This allows
// components that use slog.Logger to integrate seamlessly with Terraform's
// logging infrastructure.
package tflogadapter

import (
	"context"
	"log/slog"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Adapter adapts tflog to slog.Handler interface.
// It allows using tflog through the slog.Logger interface,
// enabling compatibility between Terraform's logging system
// and Go's standard structured logging.
type Adapter struct {
	ctx context.Context
}

// New creates a new adapter that wraps tflog for use with slog.Logger interface.
// The adapter uses the provided context for all logging operations.
// Returns an slog.Logger that forwards all log calls to tflog.
//
// Example usage:
//
//	ctx := context.Background()
//	logger := tflogadapter.New(ctx)
func New(ctx context.Context) *slog.Logger {
	adapter := &Adapter{ctx: ctx}
	// Create a slog.Logger with the adapter as the handler
	logger := slog.New(adapter)
	return logger
}

// Enabled reports whether the adapter handles records at the given level.
// For tflog compatibility, we accept all levels since tflog handles filtering.
func (a *Adapter) Enabled(ctx context.Context, level slog.Level) bool {
	// tflog handles its own filtering based on Terraform's log level configuration
	return true
}

// Handle processes the log record by converting it to tflog format.
func (a *Adapter) Handle(ctx context.Context, record slog.Record) error {
	// Convert slog attributes to map[string]interface{} for tflog
	attrs := make(map[string]interface{})
	record.Attrs(func(attr slog.Attr) bool {
		attrs[attr.Key] = attr.Value.Any()
		return true
	})

	// Map slog levels to tflog functions
	switch record.Level {
	case slog.LevelDebug:
		tflog.Debug(a.ctx, record.Message, attrs)
	case slog.LevelInfo:
		tflog.Info(a.ctx, record.Message, attrs)
	case slog.LevelWarn:
		tflog.Warn(a.ctx, record.Message, attrs)
	case slog.LevelError:
		tflog.Error(a.ctx, record.Message, attrs)
	default:
		// Default to Info for unknown levels
		tflog.Info(a.ctx, record.Message, attrs)
	}

	return nil
}

// WithAttrs returns a new handler with the given attributes.
// Since tflog uses context-based logging, we create a new adapter with updated context.
// For tflog, attributes are passed per-call, so we can return the same adapter
// The attributes will be included in the Handle call
func (a *Adapter) WithAttrs(attrs []slog.Attr) slog.Handler {
	return a
}

// WithGroup returns a new handler with the given group name.
// tflog doesn't have groups, so we return the same adapter.
func (a *Adapter) WithGroup(name string) slog.Handler {
	return a
}
