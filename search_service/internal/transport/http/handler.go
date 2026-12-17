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
	mux.HandleFunc("/swagger", h.handleSwaggerUI)
	mux.HandleFunc("/swagger/", h.handleSwaggerUI)
	mux.HandleFunc("/swagger/doc.json", h.handleSwaggerJSON)
}

func (h *HTTPHandler) handleGetMatches(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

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

func (h *HTTPHandler) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/swagger/doc.json" {
		h.handleSwaggerJSON(w, r)
		return
	}

	html := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Search Service - Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      SwaggerUIBundle({
        url: '/swagger/doc.json',
        dom_id: '#swagger-ui',
      });
    };
  </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func (h *HTTPHandler) handleSwaggerJSON(w http.ResponseWriter, r *http.Request) {
	doc := `{
  "openapi": "3.0.0",
  "info": {
    "title": "Search & Match Service API",
    "version": "1.0.0",
    "description": "API сервиса поиска и матчинга утерянных и найденных предметов"
  },
  "paths": {
    "/api/v1/matches": {
      "get": {
        "summary": "Получить список найденных пар и их оценку схожести",
        "description": "Возвращает сохраненные совпадения из PostgreSQL (score, lost_id, found_id)",
        "responses": {
          "200": { "description": "Список найденных совпадений" }
        }
      }
    }
  }
}`
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(doc))
}
