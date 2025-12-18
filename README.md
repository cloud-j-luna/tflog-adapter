# `tflog` Adapter

Package tflogadapter provides an adapter that bridges Terraform's tflog logging system with Go's standard slog.
Logger interface. This allows components that use slog.
Logger to integrate seamlessly with Terraform's logging infrastructure.

## Example Usage

```go
ctx := context.Background()
logger := tflogadapter.New(ctx)
```
