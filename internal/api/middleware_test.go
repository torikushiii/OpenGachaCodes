package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogRequestsLogsMethodPathStatusAndDuration(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := LogRequests(logger, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/codes/wuwa", nil))
	if response.Code != http.StatusTeapot {
		t.Fatalf("status=%d", response.Code)
	}
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("log line: %v", err)
	}
	if line["method"] != http.MethodGet || line["path"] != "/codes/wuwa" || line["status"] != float64(http.StatusTeapot) {
		t.Fatalf("log line=%v", line)
	}
	if _, ok := line["duration"]; !ok {
		t.Fatalf("missing duration in log line=%v", line)
	}
}

func TestLogRequestsNilLoggerReturnsNext(t *testing.T) {
	var buf bytes.Buffer
	handler := LogRequests(nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/codes/wuwa", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d", response.Code)
	}
	if buf.Len() != 0 {
		t.Fatalf("buf=%q", buf.String())
	}
}

func TestLogRequestsWritesBodyWithoutWriteHeaderLogsStatusOK(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := LogRequests(logger, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/codes/wuwa", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d", response.Code)
	}
	if !strings.Contains(buf.String(), `"status":200`) {
		t.Fatalf("buf=%q", buf.String())
	}
}

func TestLogRequestsNoOutputLogsStatusOK(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := LogRequests(logger, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/codes/wuwa", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d", response.Code)
	}
	if !strings.Contains(buf.String(), `"status":200`) {
		t.Fatalf("buf=%q", buf.String())
	}
}
