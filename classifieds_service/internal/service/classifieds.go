package service

import (
	"context"
	"errors"
	"time"

	"searching-for-lost-items/classifieds_service/internal/domain"

	"github.com/google/uuid"
)

type Storage interface {
	CreateWithOutbox(ctx context.Context, a *domain.Announcement) error
	GetByID(ctx context.Context, id string) (*domain.Announcement, error)
}

type Cache interface {
	SetActiveAnnouncement(ctx context.Context, a *domain.Announcement) error
	GetActiveAnnouncement(ctx context.Context, id string) (*domain.Announcement, error)
}

type ClassifiedsService struct {
	storage Storage
	cache   Cache
}

func NewClassifiedsService(s Storage, c Cache) *ClassifiedsService {
	return &ClassifiedsService{storage: s, cache: c}
}

func (s *ClassifiedsService) CreateAnnouncement(ctx context.Context, title, desc, category, itemType, location string) (*domain.Announcement, error) {
	if title == "" || category == "" || (itemType != "lost" && itemType != "found") {
		return nil, errors.New("invalid input data")
	}

	announcement := &domain.Announcement{
		ID:          uuid.New().String(),
		Title:       title,
		Description: desc,
		Category:    category,
		Type:        itemType,
		Location:    location,
		Status:      "active",
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.storage.CreateWithOutbox(ctx, announcement); err != nil {
		return nil, err
	}

	// Кэшируем в Redis
	_ = s.cache.SetActiveAnnouncement(ctx, announcement)

	return announcement, nil
}

func (s *ClassifiedsService) GetAnnouncement(ctx context.Context, id string) (*domain.Announcement, error) {
	// Cache-aside паттерн
	if cached, err := s.cache.GetActiveAnnouncement(ctx, id); err == nil && cached != nil {
		return cached, nil
	}

	item, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	_ = s.cache.SetActiveAnnouncement(ctx, item)
	return item, nil
}
