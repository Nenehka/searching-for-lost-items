package service

import (
	"context"
	"testing"

	"searching-for-lost-items/search_service/internal/domain"
)

type MockMatchRepo struct {
	matches []domain.Match
}

func (m *MockMatchRepo) SaveMatch(ctx context.Context, match *domain.Match) error {
	m.matches = append(m.matches, *match)
	return nil
}

func (m *MockMatchRepo) GetMatches(ctx context.Context) ([]domain.Match, error) {
	return m.matches, nil
}

type MockCacheRepo struct {
	candidates map[string][]domain.ItemPayload
}

func (m *MockCacheRepo) SaveCandidate(ctx context.Context, item *domain.ItemPayload) error {
	m.candidates[item.Type] = append(m.candidates[item.Type], *item)
	return nil
}

func (m *MockCacheRepo) GetCandidatesByType(ctx context.Context, itemType string) ([]domain.ItemPayload, error) {
	return m.candidates[itemType], nil
}

func (m *MockCacheRepo) CacheMatch(ctx context.Context, match *domain.Match) error {
	return nil
}

func TestMatcherService_CalculateSimilarity(t *testing.T) {
	svc := NewMatcherService(nil, nil)

	itemA := &domain.ItemPayload{
		Category: "documents",
		Location: "Главный корпус",
		Title:    "Синий студенческий билет",
	}

	// Полное совпадение
	itemB := &domain.ItemPayload{
		Category: "documents",
		Location: "Главный корпус",
		Title:    "Найден студенческий билет",
	}

	score := svc.CalculateSimilarity(itemA, itemB)
	if score < 0.7 {
		t.Errorf("Ожидался высокий скор (> 0.7), получено: %f", score)
	}

	// Разные категории
	itemC := &domain.ItemPayload{
		Category: "electronics",
		Location: "Главный корпус",
		Title:    "Телефон студенческий",
	}

	scoreDiff := svc.CalculateSimilarity(itemA, itemC)
	if scoreDiff != 0.0 {
		t.Errorf("Для разных категорий скор должен быть 0.0, получено: %f", scoreDiff)
	}
}

func TestMatcherService_ProcessNewItem(t *testing.T) {
	repo := &MockMatchRepo{}
	cache := &MockCacheRepo{candidates: make(map[string][]domain.ItemPayload)}
	svc := NewMatcherService(repo, cache)

	ctx := context.Background()

	// Добавляем объявление о потере
	lostItem := &domain.ItemPayload{
		ID:       "lost-1",
		Category: "keys",
		Location: "Библиотека",
		Title:    "Ключ от шкафчика",
		Type:     "lost",
	}
	_, _ = svc.ProcessNewItem(ctx, lostItem)

	// Добавляем подходящую находку
	foundItem := &domain.ItemPayload{
		ID:       "found-1",
		Category: "keys",
		Location: "Библиотека",
		Title:    "Найден ключ в библиотеке",
		Type:     "found",
	}
	matches, err := svc.ProcessNewItem(ctx, foundItem)
	if err != nil {
		t.Fatalf("Ошибка обработки: %v", err)
	}

	if len(matches) == 0 {
		t.Errorf("Ожидалось нахождение совпадения, но список пуст")
	}
	if matches[0].Score < 0.6 {
		t.Errorf("Скор найденной пары ниже порога: %f", matches[0].Score)
	}
}
