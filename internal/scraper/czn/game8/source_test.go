package game8

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSourceCollectsFixture(t *testing.T) {
	fixture, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != "test-agent" || r.Header.Get("Accept") != "text/html" {
			t.Errorf("unexpected request: %s headers=%v", r.Method, r.Header)
		}
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	now := time.Date(2026, 10, 11, 8, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	source := Source{Client: server.Client(), PageURL: server.URL, UserAgent: " test-agent ", Now: func() time.Time { return now }}
	candidates, err := source.Collect(context.Background())
	if err != nil || len(candidates) != 10 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	for _, candidate := range candidates {
		if candidate.SourceURL != server.URL || !candidate.ObservedAt.Equal(now) || candidate.ObservedAt.Location() != time.UTC {
			t.Fatalf("candidate=%+v", candidate)
		}
	}
}

func TestSourceDefaults(t *testing.T) {
	source := Source{}
	if source.ID() != "czn-game8" || source.GameSlug() != "czn" || source.URL() != DefaultPageURL {
		t.Fatalf("source=%+v", source)
	}
}

func TestSourceErrors(t *testing.T) {
	tests := []struct {
		name string
		code int
		body string
	}{
		{name: "http", code: http.StatusForbidden, body: "blocked"},
		{name: "missing section", code: http.StatusOK, body: "<html></html>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.code)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			source := Source{Client: server.Client(), PageURL: server.URL, UserAgent: "test-agent"}
			if _, err := source.Collect(context.Background()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestSourceRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", maxResponseSize+1)))
	}))
	defer server.Close()
	source := Source{Client: server.Client(), PageURL: server.URL, UserAgent: "test-agent"}
	if _, err := source.Collect(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSourceRequiresUserAgent(t *testing.T) {
	source := Source{PageURL: "http://example.invalid", UserAgent: " "}
	if _, err := source.Collect(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSourceRejectsInvalidURL(t *testing.T) {
	source := Source{PageURL: "://invalid", UserAgent: "test-agent"}
	if _, err := source.Collect(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSourceHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := Source{PageURL: "http://example.invalid", UserAgent: "test-agent"}
	if _, err := source.Collect(ctx); err == nil {
		t.Fatal("expected error")
	}
}
