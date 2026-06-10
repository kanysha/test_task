package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"subscriptions-service/internal/model"
	"subscriptions-service/internal/repository"
	"subscriptions-service/internal/utils"
)

var ErrNotFound = errors.New("subscription not found")

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	Update(ctx context.Context, sub *model.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter repository.ListFilter) ([]model.Subscription, error)
	ListForTotal(ctx context.Context, filter repository.TotalFilter) ([]model.Subscription, error)
}

type SubscriptionService struct {
	repo SubscriptionRepository
	log  *slog.Logger
}

func NewSubscriptionService(repo SubscriptionRepository, log *slog.Logger) *SubscriptionService {
	return &SubscriptionService{
		repo: repo,
		log:  log,
	}
}

func (s *SubscriptionService) Create(ctx context.Context, sub *model.Subscription) error {
	sub.ID = uuid.New()

	if err := s.repo.Create(ctx, sub); err != nil {
		s.log.Error("service failed to create subscription", slog.String("error", err.Error()))
		return err
	}

	return nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	sub, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		s.log.Error("service failed to get subscription", slog.String("id", id.String()), slog.String("error", err.Error()))
		return nil, err
	}

	return sub, nil
}

func (s *SubscriptionService) Update(ctx context.Context, sub *model.Subscription) error {
	if err := s.repo.Update(ctx, sub); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}

		s.log.Error("service failed to update subscription", slog.String("id", sub.ID.String()), slog.String("error", err.Error()))
		return err
	}

	return nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}

		s.log.Error("service failed to delete subscription", slog.String("id", id.String()), slog.String("error", err.Error()))
		return err
	}

	return nil
}

func (s *SubscriptionService) List(ctx context.Context, filter repository.ListFilter) ([]model.Subscription, error) {
	items, err := s.repo.List(ctx, filter)
	if err != nil {
		s.log.Error("service failed to list subscriptions", slog.String("error", err.Error()))
		return nil, err
	}

	return items, nil
}

func (s *SubscriptionService) Total(ctx context.Context, filter repository.TotalFilter) (int, error) {
	items, err := s.repo.ListForTotal(ctx, filter)
	if err != nil {
		s.log.Error("service failed to get subscriptions for total", slog.String("error", err.Error()))
		return 0, err
	}

	total := 0
	for _, sub := range items {
		months := utils.ActiveMonthsInPeriod(sub.StartDate, sub.EndDate, filter.From, filter.To)
		total += months * sub.Price
	}

	return total, nil
}
