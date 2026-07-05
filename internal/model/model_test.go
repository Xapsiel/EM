package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestYearMonth_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Time
		wantErr bool
	}{
		{
			name:    "корректный формат 07-2025",
			input:   `"07-2025"`,
			want:    time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "корректный формат 12-1999",
			input:   `"12-1999"`,
			want:    time.Date(1999, 12, 1, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "некорректный формат YYYY-MM",
			input:   `"2025-07"`,
			wantErr: true,
		},
		{
			name:    "некорректный формат с указанием дня",
			input:   `"15-07-2025"`,
			wantErr: true,
		},
		{
			name:    "пустая строка",
			input:   `""`,
			wantErr: false, // возвращает нулевое время
		},
		{
			name:    "значение null",
			input:   `null`,
			wantErr: false, // возвращает нулевое время
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ym YearMonth
			err := json.Unmarshal([]byte(tt.input), &ym)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ожидалось наличие ошибки: %v, получено: %v", tt.wantErr, err)
			}
			if !tt.wantErr && !ym.Time().Equal(tt.want) {
				t.Errorf("ожидалось время: %v, получено: %v", tt.want, ym.Time())
			}
		})
	}
}

func TestYearMonth_MarshalJSON(t *testing.T) {
	t.Run("маршалинг ненулевого времени", func(t *testing.T) {
		tm := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
		ym := YearMonth(tm)
		b, err := json.Marshal(ym)
		if err != nil {
			t.Fatalf("ошибка маршалинга: %v", err)
		}
		want := `"07-2025"`
		if string(b) != want {
			t.Errorf("ожидался JSON: %s, получен: %s", want, string(b))
		}
	})

	t.Run("маршалинг нулевого времени", func(t *testing.T) {
		var ym YearMonth
		b, err := json.Marshal(ym)
		if err != nil {
			t.Fatalf("ошибка маршалинга: %v", err)
		}
		want := `null`
		if string(b) != want {
			t.Errorf("ожидался JSON: %s, получен: %s", want, string(b))
		}
	})
}

func TestSubscriptionPayload_Validate(t *testing.T) {
	validUser := uuid.New()
	validStart := YearMonth(time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC))
	validEnd := YearMonth(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC))
	invalidEnd := YearMonth(time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC))
	priceVal := 400
	negPriceVal := -100

	tests := []struct {
		name    string
		payload SubscriptionPayload
		wantErr bool
	}{
		{
			name: "корректный запрос с конечной датой",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       &priceVal,
				UserID:      validUser,
				StartDate:   validStart,
				EndDate:     &validEnd,
			},
			wantErr: false,
		},
		{
			name: "корректный запрос без конечной даты",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       &priceVal,
				UserID:      validUser,
				StartDate:   validStart,
				EndDate:     nil,
			},
			wantErr: false,
		},
		{
			name: "отсутствует название сервиса",
			payload: SubscriptionPayload{
				ServiceName: "  ",
				Price:       &priceVal,
				UserID:      validUser,
				StartDate:   validStart,
			},
			wantErr: true,
		},
		{
			name: "отсутствует стоимость",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       nil,
				UserID:      validUser,
				StartDate:   validStart,
			},
			wantErr: true,
		},
		{
			name: "отрицательная стоимость",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       &negPriceVal,
				UserID:      validUser,
				StartDate:   validStart,
			},
			wantErr: true,
		},
		{
			name: "отсутствует идентификатор пользователя",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       &priceVal,
				UserID:      uuid.Nil,
				StartDate:   validStart,
			},
			wantErr: true,
		},
		{
			name: "отсутствует дата начала",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       &priceVal,
				UserID:      validUser,
				StartDate:   YearMonth(time.Time{}),
			},
			wantErr: true,
		},
		{
			name: "дата окончания идет перед датой начала",
			payload: SubscriptionPayload{
				ServiceName: "Spotify",
				Price:       &priceVal,
				UserID:      validUser,
				StartDate:   validStart,
				EndDate:     &invalidEnd,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.payload.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() ошибка наличия = %v, получена ошибка = %v", tt.wantErr, err)
			}
		})
	}
}
