package model

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

// YearMonth представляет дату в формате "MM-YYYY"
type YearMonth time.Time

func (ym *YearMonth) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		return nil
	}
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return fmt.Errorf("некорректный формат даты: ожидается MM-YYYY, получено '%s'", s)
	}
	*ym = YearMonth(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC))
	return nil
}

func (ym YearMonth) MarshalJSON() ([]byte, error) {
	t := time.Time(ym)
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte(fmt.Sprintf("\"%s\"", t.Format("01-2006"))), nil
}

// Value реализует sql/driver.Valuer для хранения в БД в виде DATE
func (ym YearMonth) Value() (driver.Value, error) {
	t := time.Time(ym)
	if t.IsZero() {
		return nil, nil
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// Scan реализует sql.Scanner для чтения типа DATE из базы данных
func (ym *YearMonth) Scan(value interface{}) error {
	if value == nil {
		*ym = YearMonth(time.Time{})
		return nil
	}
	t, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("неожиданный тип для сканирования YearMonth: %T", value)
	}
	*ym = YearMonth(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC))
	return nil
}

func (ym YearMonth) Time() time.Time {
	return time.Time(ym)
}

func (ym YearMonth) IsZero() bool {
	return time.Time(ym).IsZero()
}
