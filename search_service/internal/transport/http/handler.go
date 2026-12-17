package http

import (
	_ "embed"
	"encoding/json"
	"net/http"

	"searching-for-lost-items/search_service/internal/service"
)

//go:embed swagger.json
var swaggerSpec []byte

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

func (h *HTTPHandler) handleSwaggerJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(swaggerSpec)
}

func (h *HTTPHandler) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/swagger/doc.json" {
		h.handleSwaggerJSON(w, r)
		return
	}

	html := `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <title>Search Service - Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css" />
  <style>
    body { margin: 0; height: 100vh; display: flex; flex-direction: column; overflow: hidden; background: #f8fafc; }
    .header { height: 44px; background: #fff; border-bottom: 1px solid #e2e8f0; display: flex; align-items: center; justify-content: space-between; padding: 0 20px; font-family: sans-serif; font-size: 13px; font-weight: bold; }
    #swagger-ui { flex: 1; overflow-y: auto; }
    .swagger-ui .topbar { display: none; }
  </style>
</head>
<body>
  <div class="header">
    <span>🔍 Search Service API (Swagger 2.0)</span>
    <a href="http://localhost:3000" target="_blank" style="text-decoration: none; color: #2563eb; font-weight: normal;">← На главную (UI)</a>
  </div>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      SwaggerUIBundle({
        url: '/swagger/doc.json',
        dom_id: '#swagger-ui',
        docExpansion: 'list'
      });
    };
  </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
