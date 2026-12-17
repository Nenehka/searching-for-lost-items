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

	baseItem := &domain.ItemPayload{
		Title:    "Студенческий билет синий",
		Category: "documents",
		Location: "Библиотека",
	}

	// 1. Полностью идентичные (все 3 совпали) -> Ожидаем 1.0
	itemIdentical := &domain.ItemPayload{
		Title:    "Найден студенческий билет",
		Category: "documents",
		Location: "Библиотека",
	}
	if score := svc.CalculateSimilarity(baseItem, itemIdentical); score != 1.0 {
		t.Errorf("Ожидался скор 1.0 для полного совпадения, получено: %f", score)
	}

	// 2. Title + Location (разные категории) -> Ожидаем 0.85
	itemTitleLoc := &domain.ItemPayload{
		Title:    "Утерян студенческий",
		Category: "other", // другая категория!
		Location: "Библиотека",
	}
	if score := svc.CalculateSimilarity(baseItem, itemTitleLoc); score != 0.85 {
		t.Errorf("Ожидался скор 0.85 для Title+Location, получено: %f", score)
	}

	// 3. Title + Category (разные локации) -> Ожидаем 0.80
	itemTitleCat := &domain.ItemPayload{
		Title:    "Потерян билет студента",
		Category: "documents",
		Location: "Главный корпус столовая", // другая локация!
	}
	if score := svc.CalculateSimilarity(baseItem, itemTitleCat); score != 0.80 {
		t.Errorf("Ожидался скор 0.80 для Title+Category, получено: %f", score)
	}

	// 4. Category + Location (разные названия) -> Ожидаем 0.65
	itemCatLoc := &domain.ItemPayload{
		Title:    "Какая-то пластиковая корочка", // название не совпадает
		Category: "documents",
		Location: "Библиотека",
	}
	if score := svc.CalculateSimilarity(baseItem, itemCatLoc); score != 0.65 {
		t.Errorf("Ожидался скор 0.65 для Category+Location, получено: %f", score)
	}

	// 5. Только 1 совпадение (только категория) -> Ожидаем 0.0 (не пара)
	itemOnlyCat := &domain.ItemPayload{
		Title:    "Паспорт гражданина РФ",
		Category: "documents",
		Location: "Общежитие №3",
	}
	if score := svc.CalculateSimilarity(baseItem, itemOnlyCat); score != 0.0 {
		t.Errorf("Ожидался скор 0.0 для 1 совпадения, получено: %f", score)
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
