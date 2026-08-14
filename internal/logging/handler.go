package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
)

type PrettyHandler struct {
	w     io.Writer
	mu    *sync.Mutex
	level slog.Leveler
	attrs []slog.Attr
}

func NewPrettyHandler(w io.Writer, level slog.Leveler) *PrettyHandler {
	return &PrettyHandler{w: w, mu: &sync.Mutex{}, level: level}
}

func (h *PrettyHandler) Enabled(_ context.Context, lvl slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.level != nil {
		minLevel = h.level.Level()
	}
	return lvl >= minLevel
}

func (h *PrettyHandler) Handle(_ context.Context, r slog.Record) error {
	attrs := h.gatherAttrs(r)

	var b strings.Builder
	b.WriteString(r.Time.Format("2006-01-02 15:04:05"))
	b.WriteString(" | ")
	b.WriteString(fmt.Sprintf("%-5s", r.Level.String()))
	b.WriteString(" | ")

	if r.Message == "request" {
		h.writeRequestLine(&b, attrs)
	} else {
		b.WriteString(r.Message)
		if len(attrs) > 0 {
			b.WriteString(" | ")
			for i, attr := range attrs {
				if i > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(attr.Key)
				b.WriteByte('=')
				b.WriteString(formatValue(attr.Value))
			}
		}
	}
	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cp := make([]slog.Attr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(cp, h.attrs)
	return &PrettyHandler{w: h.w, mu: h.mu, level: h.level, attrs: append(cp, attrs...)}
}

func (h *PrettyHandler) WithGroup(string) slog.Handler {
	return h
}

func (h *PrettyHandler) gatherAttrs(r slog.Record) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(h.attrs)+r.NumAttrs())
	attrs = append(attrs, h.attrs...)
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)
		return true
	})
	return attrs
}

func (h *PrettyHandler) writeRequestLine(b *strings.Builder, attrs []slog.Attr) {
	method, path, status := "", "", ""
	duration, hasDuration := "", false
	for _, attr := range attrs {
		v := attr.Value.Resolve()
		switch attr.Key {
		case "method":
			if v.Kind() == slog.KindString {
				method = v.String()
			}
		case "path":
			if v.Kind() == slog.KindString {
				path = v.String()
			}
		case "status":
			if v.Kind() == slog.KindInt64 {
				status = strconv.FormatInt(v.Int64(), 10)
			}
		case "duration":
			if v.Kind() == slog.KindDuration {
				duration = v.Duration().String()
				hasDuration = true
			}
		}
	}
	b.WriteString(method)
	b.WriteString(" | ")
	b.WriteString(path)
	b.WriteString(" | ")
	b.WriteString(status)
	if hasDuration {
		b.WriteString(" | ")
		b.WriteString(duration)
	}
}

func formatValue(v slog.Value) string {
	v = v.Resolve()
	switch v.Kind() {
	case slog.KindString:
		s := v.String()
		if strings.ContainsAny(s, " \"") {
			return strconv.Quote(s)
		}
		return s
	case slog.KindInt64:
		return strconv.FormatInt(v.Int64(), 10)
	case slog.KindUint64:
		return strconv.FormatUint(v.Uint64(), 10)
	case slog.KindFloat64:
		return strconv.FormatFloat(v.Float64(), 'g', -1, 64)
	case slog.KindBool:
		return strconv.FormatBool(v.Bool())
	case slog.KindDuration:
		return v.Duration().String()
	default:
		return v.String()
	}
}
