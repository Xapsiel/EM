package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"effective-mobile/internal/model"
	"effective-mobile/internal/repository"

	"github.com/google/uuid"
)

type mockRepository struct {
	subscriptions []model.Subscription
	err           error
}

func (m *mockRepository) Create(ctx context.Context, sub *model.Subscription) error {
	if m.err != nil {
		return m.err
	}
	m.subscriptions = append(m.subscriptions, *sub)
	return nil
}

func (m *mockRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, sub := range m.subscriptions {
		if sub.ID == id {
			return &sub, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *mockRepository) Update(ctx context.Context, sub *model.Subscription) error {
	if m.err != nil {
		return m.err
	}
	for i, s := range m.subscriptions {
		if s.ID == sub.ID {
			m.subscriptions[i] = *sub
			return nil
		}
	}
	return repository.ErrNotFound
}

func (m *mockRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.err != nil {
		return m.err
	}
	for i, sub := range m.subscriptions {
		if sub.ID == id {
			m.subscriptions = append(m.subscriptions[:i], m.subscriptions[i+1:]...)
			return nil
		}
	}
	return repository.ErrNotFound
}

func (m *mockRepository) List(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error) {
	if m.err != nil {
		return nil, m.err
	}
	if userID == nil {
		return m.subscriptions, nil
	}
	var res []model.Subscription
	for _, sub := range m.subscriptions {
		if sub.UserID == *userID {
			res = append(res, sub)
		}
	}
	return res, nil
}

func (m *mockRepository) CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName *string, from, to time.Time) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	var totalCost int64
	for _, sub := range m.subscriptions {
		if sub.UserID != userID {
			continue
		}
		if serviceName != nil && sub.ServiceName != *serviceName {
			continue
		}

		subStart := sub.StartDate.Time()
		overlapStart := subStart
		if overlapStart.Before(from) {
			overlapStart = from
		}

		overlapEnd := to
		if sub.EndDate != nil && !sub.EndDate.IsZero() {
			subEnd := sub.EndDate.Time()
			if subEnd.Before(to) {
				overlapEnd = subEnd
			}
		}

		if !overlapStart.After(overlapEnd) {
			months := (overlapEnd.Year() - overlapStart.Year()) * 12 + int(overlapEnd.Month() - overlapStart.Month()) + 1
			totalCost += int64(months * sub.Price)
		}
	}
	return totalCost, nil
}

func TestSubscriptionService_CreateSubscription(t *testing.T) {
	repo := &mockRepository{}
	svc := NewSubscriptionService(repo)
	priceVal := 300
	userID := uuid.New()

	t.Run("успешное создание подписки", func(t *testing.T) {
		payload := model.SubscriptionPayload{
			ServiceName: "Netflix",
			Price:       &priceVal,
			UserID:      userID,
			StartDate:   model.YearMonth(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
		}

		sub, err := svc.CreateSubscription(context.Background(), payload)
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if sub.ServiceName != "Netflix" || sub.Price != 300 || sub.UserID != userID {
			t.Errorf("неверные данные полей созданной подписки: %+v", sub)
		}
	})

	t.Run("ошибка валидации подписки", func(t *testing.T) {
		payload := model.SubscriptionPayload{
			ServiceName: "", // пустое имя
			Price:       &priceVal,
			UserID:      userID,
			StartDate:   model.YearMonth(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
		}

		_, err := svc.CreateSubscription(context.Background(), payload)
		if err == nil {
			t.Fatal("ожидалась ошибка валидации, получен nil")
		}
	})
}

func TestSubscriptionService_CalculateTotalCost(t *testing.T) {
	userID := uuid.New()
	priceVal1 := 200
	priceVal2 := 500

	repo := &mockRepository{
		subscriptions: []model.Subscription{
			{
				ID:          uuid.New(),
				ServiceName: "Yandex Plus",
				Price:       priceVal1,
				UserID:      userID,
				StartDate:   model.YearMonth(time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)),
				EndDate:     func() *model.YearMonth { ym := model.YearMonth(time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)); return &ym }(),
			},
			{
				ID:          uuid.New(),
				ServiceName: "YouTube Premium",
				Price:       priceVal2,
				UserID:      userID,
				StartDate:   model.YearMonth(time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)),
				EndDate:     nil, // бессрочная подписка
			},
		},
	}
	svc := NewSubscriptionService(repo)

	t.Run("проверка некорректного периода", func(t *testing.T) {
		from := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
		_, err := svc.CalculateTotalCost(context.Background(), userID, nil, from, to)
		if !errors.Is(err, ErrInvalidPeriod) {
			t.Errorf("ожидалась ошибка ErrInvalidPeriod, получена: %v", err)
		}
	})

	t.Run("расчет стоимости с учетом пересекающихся месяцев", func(t *testing.T) {
		// Период: 06-2025 to 08-2025 (3 месяца)
		// Yandex Plus: активна с 05-2025 по 08-2025. Пересечение: 06-2025 по 08-2025 -> 3 месяца * 200 = 600
		// YouTube Premium: активна с 07-2025. Пересечение: 07-2025 по 08-2025 -> 2 месяца * 500 = 1000
		// Итого: 1600
		from := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC) // дата будет нормализована сервисом
		to := time.Date(2025, 8, 20, 0, 0, 0, 0, time.UTC)  // дата будет нормализована сервисом

		total, err := svc.CalculateTotalCost(context.Background(), userID, nil, from, to)
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if total != 1600 {
			t.Errorf("ожидался итог: 1600, получен: %d", total)
		}
	})

	t.Run("расчет стоимости с фильтром по названию сервиса", func(t *testing.T) {
		from := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)
		filter := "Yandex Plus"

		total, err := svc.CalculateTotalCost(context.Background(), userID, &filter, from, to)
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if total != 600 {
			t.Errorf("ожидался итог: 600, получен: %d", total)
		}
	})
}
