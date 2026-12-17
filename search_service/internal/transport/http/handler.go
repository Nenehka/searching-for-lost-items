package http

import (
	"encoding/json"
	"net/http"

	"searching-for-lost-items/search_service/internal/service"
)

type HTTPHandler struct {
	matcher *service.MatcherService
}

func NewHTTPHandler(matcher *service.MatcherService) *HTTPHandler {
	return &HTTPHandler{matcher: matcher}
}

func (h *HTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/matches", h.handleGetMatches)
	mux.HandleFunc("/swagger", h.handleSwagger)
}

func (h *HTTPHandler) handleGetMatches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	matches, err := h.matcher.ListMatches(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(matches)
}

func (h *HTTPHandler) handleSwagger(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head><title>Search API Documentation</title></head>
	<body>
		<h1>Search & Match Service API</h1>
		<h3>Endpoints:</h3>
		<ul>
			<li><b>GET /api/v1/matches</b> - Список найденных пар ("потеряно-найдено") с коэффициентом оценки</li>
		</ul>
	</body>
	</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
