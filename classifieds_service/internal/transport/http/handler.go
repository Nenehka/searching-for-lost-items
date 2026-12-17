package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"searching-for-lost-items/classifieds_service/internal/service"
)

type HTTPHandler struct {
	service *service.ClassifiedsService
}

func NewHTTPHandler(svc *service.ClassifiedsService) *HTTPHandler {
	return &HTTPHandler{service: svc}
}

type CreateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Type        string `json:"type"` // "lost" | "found"
	Location    string `json:"location"`
}

func (h *HTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/announcements", h.handleAnnouncements)
	mux.HandleFunc("/api/v1/announcements/", h.handleGetAnnouncement)
	mux.HandleFunc("/swagger", h.handleSwagger)
}

func (h *HTTPHandler) handleAnnouncements(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	item, err := h.service.CreateAnnouncement(r.Context(), req.Title, req.Description, req.Category, req.Type, req.Location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(item)
}

func (h *HTTPHandler) handleGetAnnouncement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/announcements/")
	item, err := h.service.GetAnnouncement(r.Context(), id)
	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// Swagger / Демо документация прямо из коробки
func (h *HTTPHandler) handleSwagger(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head><title>Classifieds API Documentation</title></head>
	<body>
		<h1>Classifieds Service API (Университетские Потеряшки)</h1>
		<h3>Endpoints:</h3>
		<ul>
			<li><b>POST /api/v1/announcements</b> - Создать объявление о потере/находке</li>
			<li><b>GET /api/v1/announcements/{id}</b> - Получить информацию об объявлении</li>
		</ul>
	</body>
	</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
