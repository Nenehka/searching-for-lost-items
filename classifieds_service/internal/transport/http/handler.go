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
	mux.HandleFunc("/swagger", h.handleSwaggerUI)
	mux.HandleFunc("/swagger/", h.handleSwaggerUI)
	mux.HandleFunc("/swagger/doc.json", h.handleSwaggerJSON)
}

func (h *HTTPHandler) handleAnnouncements(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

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

	id := strings.TrimPrefix(r.URL.Path, "/api/v1/announcements/")
	item, err := h.service.GetAnnouncement(r.Context(), id)
	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// Полноценный интерактивный Swagger UI
func (h *HTTPHandler) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/swagger/doc.json" {
		h.handleSwaggerJSON(w, r)
		return
	}

	html := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Classifieds Service - Swagger UI</title>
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

// Спецификация OpenAPI 3.0
func (h *HTTPHandler) handleSwaggerJSON(w http.ResponseWriter, r *http.Request) {
	doc := `{
  "openapi": "3.0.0",
  "info": {
    "title": "Classifieds Service API",
    "version": "1.0.0",
    "description": "API сервиса обработки объявлений о потерянных и найденных вещах"
  },
  "paths": {
    "/api/v1/announcements": {
      "post": {
        "summary": "Создать объявление о потере/находке",
        "description": "Сохраняет объявление в PostgreSQL, создает Outbox-событие и отправляет в Kafka",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["title", "category", "type", "location"],
                "properties": {
                  "title": { "type": "string", "example": "Студенческий билет" },
                  "description": { "type": "string", "example": "Синий билет на имя Иванов" },
                  "category": { "type": "string", "example": "documents" },
                  "type": { "type": "string", "enum": ["lost", "found"], "example": "lost" },
                  "location": { "type": "string", "example": "Библиотека" }
                }
              }
            }
          }
        },
        "responses": {
          "201": { "description": "Объявление успешно создано" },
          "400": { "description": "Некорректные входные данные" }
        }
      }
    },
    "/api/v1/announcements/{id}": {
      "get": {
        "summary": "Получить актуальное объявление по ID",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "description": "UUID объявления",
            "schema": { "type": "string" }
          }
        ],
        "responses": {
          "200": { "description": "Данные объявления получены" },
          "404": { "description": "Объявление не найдено" }
        }
      }
    }
  }
}`
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(doc))
}
