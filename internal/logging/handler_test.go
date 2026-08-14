package logging

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func logAfterTimestamp(t *testing.T, level slog.Leveler, fn func(*slog.Logger)) string {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(NewPrettyHandler(&buf, level))
	fn(logger)
	line := buf.String()
	if !strings.HasSuffix(line, "\n") {
		t.Fatalf("line does not end with newline: %q", line)
	}
	line = strings.TrimSuffix(line, "\n")
	if i := strings.Index(line, " | "); i >= 0 {
		return line[i+len(" | "):]
	}
	return line
}

func TestRequestLine(t *testing.T) {
	dur := 2530955 * time.Nanosecond
	rest := logAfterTimestamp(t, nil, func(l *slog.Logger) {
		l.Info("request", "method", "GET", "path", "/codes/wuwa", "status", 200, "duration", dur)
	})
	want := "INFO  | GET | /codes/wuwa | 200 | " + dur.String()
	if rest != want {
		t.Errorf("got %q, want %q", rest, want)
	}
}

func TestRequestLineWithoutDuration(t *testing.T) {
	rest := logAfterTimestamp(t, nil, func(l *slog.Logger) {
		l.Info("request", "method", "POST", "path", "/codes", "status", 404)
	})
	want := "INFO  | POST | /codes | 404"
	if rest != want {
		t.Errorf("got %q, want %q", rest, want)
	}
}

func TestNonRequestLine(t *testing.T) {
	rest := logAfterTimestamp(t, nil, func(l *slog.Logger) {
		l.Info("collection finished", "codes", 318, "issues", 3)
	})
	want := "INFO  | collection finished | codes=318 issues=3"
	if rest != want {
		t.Errorf("got %q, want %q", rest, want)
	}
}

func TestNonRequestLineWithoutAttrs(t *testing.T) {
	rest := logAfterTimestamp(t, nil, func(l *slog.Logger) {
		l.Warn("something happened")
	})
	want := "WARN  | something happened"
	if rest != want {
		t.Errorf("got %q, want %q", rest, want)
	}
}

func TestQuotedValue(t *testing.T) {
	rest := logAfterTimestamp(t, nil, func(l *slog.Logger) {
		l.Error("collection issue", "source", "genshin-hoyolab", "error", "HoYoLAB response contains no active exchange codes")
	})
	want := `ERROR | collection issue | source=genshin-hoyolab error="HoYoLAB response contains no active exchange codes"`
	if rest != want {
		t.Errorf("got %q, want %q", rest, want)
	}
}

func TestWithAttrsDoesNotAlias(t *testing.T) {
	var buf bytes.Buffer
	h := NewPrettyHandler(&buf, nil)
	withSource := h.WithAttrs([]slog.Attr{slog.String("source", "genshin-hoyolab")})
	slog.New(withSource).Info("collection finished", "codes", 318)
	if got := buf.String(); !strings.Contains(got, "source=genshin-hoyolab") {
		t.Errorf("line missing accumulated attr: %q", got)
	}
	buf.Reset()
	slog.New(h).Info("collection finished", "codes", 318)
	if got := buf.String(); strings.Contains(got, "source=") {
		t.Errorf("base handler was mutated by WithAttrs: %q", got)
	}
}

func TestEnabled(t *testing.T) {
	ctx := context.Background()
	h := NewPrettyHandler(io.Discard, nil)
	if h.Enabled(ctx, slog.LevelDebug) {
		t.Error("debug should be disabled at default info level")
	}
	if !h.Enabled(ctx, slog.LevelInfo) {
		t.Error("info should be enabled at default info level")
	}
	hErr := NewPrettyHandler(io.Discard, slog.LevelError)
	if hErr.Enabled(ctx, slog.LevelWarn) {
		t.Error("warn should be disabled at error level")
	}
	if !hErr.Enabled(ctx, slog.LevelError) {
		t.Error("error should be enabled at error level")
	}
}
