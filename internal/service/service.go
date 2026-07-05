package service

import (
	"context"
	"errors"
	"time"

	"effective-mobile/internal/model"

	"github.com/google/uuid"
)

var (
	ErrInvalidPeriod = errors.New("дата начала периода не может быть позже даты окончания")
)

// Service описывает интерфейс бизнес-логики управления подписками
type Service interface {
	CreateSubscription(ctx context.Context, payload model.SubscriptionPayload) (*model.Subscription, error)
	GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	UpdateSubscription(ctx context.Context, id uuid.UUID, payload model.SubscriptionPayload) (*model.Subscription, error)
	DeleteSubscription(ctx context.Context, id uuid.UUID) error
	ListSubscriptions(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error)
	CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName *string, from, to time.Time) (int64, error)
}
