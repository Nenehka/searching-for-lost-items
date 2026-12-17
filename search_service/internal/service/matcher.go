package service

import (
	"context"
	"strings"
	"time"

	"searching-for-lost-items/search_service/internal/domain"

	"github.com/google/uuid"
)

type MatchRepository interface {
	SaveMatch(ctx context.Context, m *domain.Match) error
	GetMatches(ctx context.Context) ([]domain.Match, error)
}

type CacheRepository interface {
	SaveCandidate(ctx context.Context, item *domain.ItemPayload) error
	GetCandidatesByType(ctx context.Context, itemType string) ([]domain.ItemPayload, error)
	CacheMatch(ctx context.Context, m *domain.Match) error
}

type MatcherService struct {
	repo  MatchRepository
	cache CacheRepository
}

func NewMatcherService(repo MatchRepository, cache CacheRepository) *MatcherService {
	return &MatcherService{repo: repo, cache: cache}
}

// CalculateSimilarity вычисляет оценку сходства (0.0 - 1.0)
func (s *MatcherService) CalculateSimilarity(itemA, itemB *domain.ItemPayload) float64 {
	if itemA.Category != itemB.Category {
		return 0.0 // Разные категории - не совпадение
	}

	score := 0.4 // Базовый вес за совпадение категории

	// Проверка локации (например: "Корпус А", "Библиотека")
	if strings.EqualFold(itemA.Location, itemB.Location) {
		score += 0.3
	}

	// Анализ совпадения ключевых слов в названии
	wordsA := strings.Fields(strings.ToLower(itemA.Title))
	wordsB := strings.Fields(strings.ToLower(itemB.Title))
	for _, wA := range wordsA {
		for _, wB := range wordsB {
			if wA == wB && len(wA) > 2 {
				score += 0.3
				break
			}
		}
	}

	if score > 1.0 {
		score = 1.0
	}
	return score
}

// ProcessNewItem ищет совпадения против противоположного типа (lost <-> found)
func (s *MatcherService) ProcessNewItem(ctx context.Context, newItem *domain.ItemPayload) ([]*domain.Match, error) {
	// Сохраняем текущий элемент в кэш кандидатов
	_ = s.cache.SaveCandidate(ctx, newItem)

	// Ищем кандидатов противоположного типа
	targetType := "found"
	if newItem.Type == "found" {
		targetType = "lost"
	}

	candidates, err := s.cache.GetCandidatesByType(ctx, targetType)
	if err != nil {
		return nil, err
	}

	var foundMatches []*domain.Match
	for _, cand := range candidates {
		candCopy := cand
		score := s.CalculateSimilarity(newItem, &candCopy)

		// Порог совпадения
		if score >= 0.6 {
			lostID := newItem.ID
			foundID := candCopy.ID
			if newItem.Type == "found" {
				lostID = candCopy.ID
				foundID = newItem.ID
			}

			match := &domain.Match{
				ID:        uuid.New().String(),
				LostID:    lostID,
				FoundID:   foundID,
				Score:     score,
				Status:    "FOUND_PAIR",
				CreatedAt: time.Now().UTC(),
			}

			// Запись найденной пары и оценки в БД находок и Redis
			if err := s.repo.SaveMatch(ctx, match); err == nil {
				_ = s.cache.CacheMatch(ctx, match)
				foundMatches = append(foundMatches, match)
			}
		}
	}

	return foundMatches, nil
}

func (s *MatcherService) ListMatches(ctx context.Context) ([]domain.Match, error) {
	return s.repo.GetMatches(ctx)
}
