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

// cleanWord убирает знаки препинания и приводит к нижнему регистру
func cleanWord(w string) string {
	return strings.TrimFunc(strings.ToLower(w), func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSpace(r)
	})
}

// normalizeType приводит любые варианты к "lost" или "found"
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

// checkTitleMatch проверяет, есть ли пересечение значимых слов в названиях
func checkTitleMatch(titleA, titleB string) bool {
	wordsA := strings.Fields(titleA)
	wordsB := strings.Fields(titleB)

	for _, rawA := range wordsA {
		wA := cleanWord(rawA)
		if len([]rune(wA)) < 3 { // пропускаем предлоги и короткие союзы
			continue
		}
		for _, rawB := range wordsB {
			wB := cleanWord(rawB)
			if len([]rune(wB)) < 3 {
				continue
			}
			// Совпадение слов или корней
			if wA == wB || strings.Contains(wA, wB) || strings.Contains(wB, wA) {
				return true
			}
		}
	}
	return false
}

// checkLocationMatch проверяет совпадение локаций
func checkLocationMatch(locA, locB string) bool {
	lA := strings.TrimSpace(strings.ToLower(locA))
	lB := strings.TrimSpace(strings.ToLower(locB))
	if lA == "" || lB == "" {
		return false
	}
	return lA == lB || strings.Contains(lA, lB) || strings.Contains(lB, lA)
}

// checkCategoryMatch проверяет совпадение категорий
func checkCategoryMatch(catA, catB string) bool {
	cA := strings.TrimSpace(strings.ToLower(catA))
	cB := strings.TrimSpace(strings.ToLower(catB))
	return cA != "" && cA == cB
}

// CalculateSimilarity вычисляет схожесть по правилу "любые 2 из 3" или "все 3"
func (s *MatcherService) CalculateSimilarity(itemA, itemB *domain.ItemPayload) float64 {
	hasTitle := checkTitleMatch(itemA.Title, itemB.Title)
	hasLocation := checkLocationMatch(itemA.Location, itemB.Location)
	hasCategory := checkCategoryMatch(itemA.Category, itemB.Category)

	// Подсчитываем количество совпавших параметров
	matchesCount := 0
	if hasTitle {
		matchesCount++
	}
	if hasLocation {
		matchesCount++
	}
	if hasCategory {
		matchesCount++
	}

	// 1. Полное совпадение: Title + Location + Category (3 из 3)
	if matchesCount == 3 {
		return 1.0
	}

	// 2. Совпадение 2 из 3:
	if hasTitle && hasLocation {
		// Совпало название и место (даже если пользователь выбрал другую категорию)
		return 0.85
	}
	if hasTitle && hasCategory {
		// Совпало название и категория (локация не совпала или указана приблизительно)
		return 0.80
	}
	if hasCategory && hasLocation {
		// Совпала категория и место (например: ключи в библиотеке, но названия сформулированы по-разному)
		return 0.65
	}

	// Меньше двух совпадений (0 или 1) — не считается парой
	return 0.0
}

func (s *MatcherService) ProcessNewItem(ctx context.Context, newItem *domain.ItemPayload) ([]*domain.Match, error) {
	newItem.Type = normalizeType(newItem.Type)

	// Сохраняем в кэш Redis
	if err := s.cache.SaveCandidate(ctx, newItem); err != nil {
		log.Printf("[Matcher] Ошибка сохранения кандидата в Redis: %v", err)
	}

	// Определяем противоположный тип
	targetType := "found"
	if newItem.Type == "found" {
		targetType = "lost"
	}

	candidates, err := s.cache.GetCandidatesByType(ctx, targetType)
	if err != nil {
		log.Printf("[Matcher] Ошибка получения кандидатов из Redis: %v", err)
		return nil, err
	}

	var foundMatches []*domain.Match
	for _, cand := range candidates {
		candCopy := cand
		score := s.CalculateSimilarity(newItem, &candCopy)

		// Порог срабатывания >= 0.60
		if score >= 0.60 {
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
				log.Printf("[Matcher] Ошибка сохранения в БД: %v", err)
				continue
			}

			_ = s.cache.CacheMatch(ctx, match)
			foundMatches = append(foundMatches, match)
			log.Printf("[Matcher] Найдено совпадение! Потеря: %s <-> Находка: %s (Оценка: %.2f)", lostID, foundID, score)
		}
	}

	return foundMatches, nil
}

func (s *MatcherService) ListMatches(ctx context.Context) ([]domain.Match, error) {
	return s.repo.GetMatches(ctx)
}
