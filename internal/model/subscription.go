package model

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Subscription представляет модель базы данных и HTTP-ответ для подписки пользователя
type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   YearMonth  `json:"start_date"`
	EndDate     *YearMonth `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// SubscriptionPayload представляет структуру запроса для создания/обновления подписки
type SubscriptionPayload struct {
	ServiceName string     `json:"service_name"`
	Price       *int       `json:"price"` // Указатель для проверки присутствия поля в запросе
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   YearMonth  `json:"start_date"`
	EndDate     *YearMonth `json:"end_date,omitempty"`
}

// Validate проверяет корректность заполнения полей запроса подписки
func (p *SubscriptionPayload) Validate() error {
	if strings.TrimSpace(p.ServiceName) == "" {
		return errors.New("название сервиса (service_name) обязательно для заполнения")
	}
	if p.Price == nil {
		return errors.New("стоимость подписки (price) обязательна для заполнения")
	}
	if *p.Price < 0 {
		return errors.New("стоимость подписки (price) не может быть отрицательной")
	}
	if p.UserID == uuid.Nil {
		return errors.New("идентификатор пользователя (user_id) должен быть валидным UUID")
	}
	if p.StartDate.IsZero() {
		return errors.New("дата начала подписки (start_date) обязательна в формате MM-YYYY")
	}
	if p.EndDate != nil && !p.EndDate.IsZero() {
		if p.EndDate.Time().Before(p.StartDate.Time()) {
			return errors.New("дата окончания подписки (end_date) не может быть раньше даты начала")
		}
	}
	return nil
}
