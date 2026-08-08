package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"opengachacodes/internal/domain"
)

// basePath is the mount point used in production (api.ennead.cc/codes).
const basePath = "/codes"

type Store interface {
	ListGames(context.Context) ([]domain.Game, error)
	GameExists(context.Context, string) (bool, error)
	ListActiveCodes(context.Context, string, time.Time) ([]domain.Code, error)
}

type Handler struct {
	Store Store
	Now   func() time.Time
}

type codeResponse struct {
	Code    string   `json:"code"`
	Rewards []string `json:"rewards"`
}

type errorResponse struct {
	StatusCode int         `json:"statusCode"`
	Error      errorDetail `json:"error"`
}

type errorDetail struct {
	Message string `json:"message"`
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := trimBasePath(r.URL.Path)
	if path == "/games" {
		h.listGames(w, r)
		return
	}
	if slug, ok := gameSlug(path); ok {
		h.listCodes(w, r, slug)
		return
	}
	writeError(w, http.StatusNotFound, "not found")
}

func (h Handler) listGames(w http.ResponseWriter, r *http.Request) {
	games, err := h.Store.ListGames(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if games == nil {
		games = []domain.Game{}
	}
	writeJSON(w, http.StatusOK, games)
}

func (h Handler) listCodes(w http.ResponseWriter, r *http.Request, slug string) {
	exists, err := h.Store.GameExists(r.Context(), slug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if !exists {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}
	now := time.Now().UTC()
	if h.Now != nil {
		now = h.Now().UTC()
	}
	codes, err := h.Store.ListActiveCodes(r.Context(), slug, now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response := make([]codeResponse, 0, len(codes))
	for _, code := range codes {
		rewards := make([]string, len(code.Rewards))
		for i, reward := range code.Rewards {
			rewards[i] = strings.ReplaceAll(reward, "×", "x")
		}
		response = append(response, codeResponse{Code: code.Code, Rewards: rewards})
	}
	writeJSON(w, http.StatusOK, response)
}

// trimBasePath drops the optional /codes mount prefix so the API answers the
// same routes whether or not the reverse proxy forwards it.
func trimBasePath(path string) string {
	if path == basePath {
		return "/"
	}
	if rest, ok := strings.CutPrefix(path, basePath+"/"); ok {
		return "/" + rest
	}
	return path
}

// gameSlug matches a single-segment path such as /wuwa. The /games listing is
// routed before this, so it can never be read as a slug.
func gameSlug(path string) (string, bool) {
	slug := strings.TrimPrefix(path, "/")
	if slug == "" || strings.Contains(slug, "/") {
		return "", false
	}
	return slug, true
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{
		StatusCode: status,
		Error:      errorDetail{Message: message},
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
