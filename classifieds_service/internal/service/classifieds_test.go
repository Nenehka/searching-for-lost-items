package service

import (
	"context"
	"testing"

	"searching-for-lost-items/classifieds_service/internal/domain"
)

type MockStorage struct {
	items map[string]*domain.Announcement
}

func (m *MockStorage) CreateWithOutbox(ctx context.Context, a *domain.Announcement) error {
	m.items[a.ID] = a
	return nil
}

func (m *MockStorage) GetByID(ctx context.Context, id string) (*domain.Announcement, error) {
	return m.items[id], nil
}

type MockCache struct {
	cache map[string]*domain.Announcement
}

func (m *MockCache) SetActiveAnnouncement(ctx context.Context, a *domain.Announcement) error {
	m.cache[a.ID] = a
	return nil
}

func (m *MockCache) GetActiveAnnouncement(ctx context.Context, id string) (*domain.Announcement, error) {
	return m.cache[id], nil
}

func TestClassifiedsService_CreateAnnouncement(t *testing.T) {
	storage := &MockStorage{items: make(map[string]*domain.Announcement)}
	cache := &MockCache{cache: make(map[string]*domain.Announcement)}
	svc := NewClassifiedsService(storage, cache)

	ctx := context.Background()

	// 1. Позитивный сценарий
	item, err := svc.CreateAnnouncement(ctx, "Студенческий билет", "Утерян синий билет", "documents", "lost", "Корпус Б")
	if err != nil {
		t.Fatalf("Ожидался успех, получена ошибка: %v", err)
	}
	if item.ID == "" || item.Title != "Студенческий билет" {
		t.Errorf("Некорректные поля созданного объекта: %+v", item)
	}

	// 2. Негативный сценарий (недопустимый type)
	_, err = svc.CreateAnnouncement(ctx, "Ключи", "В связке", "keys", "unknown_type", "Аудитория 101")
	if err == nil {
		t.Error("Ожидалась ошибка валидации типа, получен nil")
	}
}
