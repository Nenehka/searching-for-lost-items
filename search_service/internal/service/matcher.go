package service

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode"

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

// cleanWord убирает знаки препинания вокруг слова
func cleanWord(w string) string {
	return strings.TrimFunc(strings.ToLower(w), func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSpace(r)
	})
}

// CalculateSimilarity вычисляет оценку сходства (0.0 - 1.0)
func (s *MatcherService) CalculateSimilarity(itemA, itemB *domain.ItemPayload) float64 {
	catA := strings.TrimSpace(strings.ToLower(itemA.Category))
	catB := strings.TrimSpace(strings.ToLower(itemB.Category))

	// Разные категории — точно не совпадение
	if catA != catB {
		return 0.0
	}

	score := 0.4 // Базовый вес за одинаковую категорию

	// Сравнение локаций (без учета регистра и пробелов)
	locA := strings.TrimSpace(strings.ToLower(itemA.Location))
	locB := strings.TrimSpace(strings.ToLower(itemB.Location))
	if locA != "" && locB != "" && (locA == locB || strings.Contains(locA, locB) || strings.Contains(locB, locA)) {
		score += 0.3
	}

	// Сравнение ключевых слов в названиях
	wordsA := strings.Fields(itemA.Title)
	wordsB := strings.Fields(itemB.Title)

	wordMatched := false
	for _, rawA := range wordsA {
		wA := cleanWord(rawA)
		if len([]rune(wA)) < 3 {
			continue
		}
		for _, rawB := range wordsB {
			wB := cleanWord(rawB)
			if len([]rune(wB)) < 3 {
				continue
			}
			if wA == wB {
				score += 0.3
				wordMatched = true
				break
			}
		}
		if wordMatched {
			break
		}
	}

	if score > 1.0 {
		score = 1.0
	}
	return score
}

// normalizeType приводит любые варианты (announcement_type_lost, LOST) к "lost" или "found"
func normalizeType(t string) string {
	lower := strings.ToLower(strings.TrimSpace(t))
	if strings.Contains(lower, "lost") {
		return "lost"
	}
	if strings.Contains(lower, "found") {
		return "found"
	}
	return lower
}

func (s *MatcherService) ProcessNewItem(ctx context.Context, newItem *domain.ItemPayload) ([]*domain.Match, error) {
	// Нормализуем тип к "lost" или "found"
	newItem.Type = normalizeType(newItem.Type)

	// 1. Сохраняем текущее объявление в Redis
	if err := s.cache.SaveCandidate(ctx, newItem); err != nil {
		log.Printf("[Matcher] Ошибка сохранения кандидата в Redis: %v", err)
	}

	// 2. Ищем строго противоположный тип
	targetType := "found"
	if newItem.Type == "found" {
		targetType = "lost"
	}

	candidates, err := s.cache.GetCandidatesByType(ctx, targetType)
	if err != nil {
		log.Printf("[Matcher] Ошибка получения кандидатов из Redis: %v", err)
		return nil, err
	}

	log.Printf("[Matcher] Поиск пар для [%s] (тип: %s, категория: %s). Кандидатов в Redis противоположного типа (%s): %d",
		newItem.ID, newItem.Type, newItem.Category, targetType, len(candidates))

	var foundMatches []*domain.Match
	for _, cand := range candidates {
		candCopy := cand
		score := s.CalculateSimilarity(newItem, &candCopy)

		log.Printf("[Matcher] Сравнение с кандидатом %s: Скор = %.2f (Категории: '%s' vs '%s')",
			candCopy.ID, score, newItem.Category, candCopy.Category)

		// Порог совпадения: 0.6 и выше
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

			if err := s.repo.SaveMatch(ctx, match); err != nil {
				log.Printf("[Matcher] Ошибка сохранения совпадения в Postgres: %v", err)
				continue
			}

			_ = s.cache.CacheMatch(ctx, match)
			foundMatches = append(foundMatches, match)
			log.Printf("[Matcher] УСПЕХ! Найдена пара: Потеряно=%s <-> Найдено=%s (Скор: %.2f)", lostID, foundID, score)
		}
	}

	return foundMatches, nil
}

func (s *MatcherService) ListMatches(ctx context.Context) ([]domain.Match, error) {
	return s.repo.GetMatches(ctx)
}
