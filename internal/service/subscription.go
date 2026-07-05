package service

import (
	"context"
	"errors"
	"time"

	"effective-mobile/internal/model"
	"effective-mobile/internal/repository"

	"github.com/google/uuid"
)

type subscriptionService struct {
	repo repository.Repository
}

func NewSubscriptionService(repo repository.Repository) Service {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) CreateSubscription(ctx context.Context, payload model.SubscriptionPayload) (*model.Subscription, error) {
	if err := payload.Validate(); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	sub := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: payload.ServiceName,
		Price:       *payload.Price,
		UserID:      payload.UserID,
		StartDate:   payload.StartDate,
		EndDate:     payload.EndDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func (s *subscriptionService) GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	if id == uuid.Nil {
		return nil, errors.New("некорректный идентификатор подписки")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) UpdateSubscription(ctx context.Context, id uuid.UUID, payload model.SubscriptionPayload) (*model.Subscription, error) {
	if id == uuid.Nil {
		return nil, errors.New("некорректный идентификатор подписки")
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}

	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	sub.ServiceName = payload.ServiceName
	sub.Price = *payload.Price
	sub.UserID = payload.UserID
	sub.StartDate = payload.StartDate
	sub.EndDate = payload.EndDate
	sub.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

func (s *subscriptionService) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("некорректный идентификатор подписки")
	}
	return s.repo.Delete(ctx, id)
}

func (s *subscriptionService) ListSubscriptions(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error) {
	if userID != nil && *userID == uuid.Nil {
		return nil, errors.New("некорректный идентификатор пользователя")
	}
	return s.repo.List(ctx, userID)
}

func (s *subscriptionService) CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName *string, from, to time.Time) (int64, error) {
	if userID == uuid.Nil {
		return 0, errors.New("некорректный идентификатор пользователя")
	}
	if from.After(to) {
		return 0, ErrInvalidPeriod
	}

	fromNorm := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
	toNorm := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, time.UTC)

	return s.repo.CalculateTotalCost(ctx, userID, serviceName, fromNorm, toNorm)
}
