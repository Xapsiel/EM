package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"effective-mobile/internal/model"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	Update(ctx context.Context, sub *model.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error)
	CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName *string, from, to time.Time) (int64, error)
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Create(ctx context.Context, sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.CreatedAt,
		sub.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("не удалось вставить запись о подписке: %w", err)
	}
	return nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`
	var sub model.Subscription
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("не удалось получить подписку по id: %w", err)
	}
	return &sub, nil
}

func (r *postgresRepository) Update(ctx context.Context, sub *model.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5, updated_at = $6
		WHERE id = $7
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.UpdatedAt,
		sub.ID,
	)
	if err != nil {
		return fmt.Errorf("не удалось обновить подписку: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось проверить количество затронутых строк: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *postgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM subscriptions
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить подписку: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось проверить количество затронутых строк: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *postgresRepository) List(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error) {
	var query string
	var rows *sql.Rows
	var err error

	if userID != nil {
		query = `
			SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
			FROM subscriptions
			WHERE user_id = $1
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, query, *userID)
	} else {
		query = `
			SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
			FROM subscriptions
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, query)
	}

	if err != nil {
		return nil, fmt.Errorf("не удалось получить список подписок: %w", err)
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("не удалось отсканировать строку подписки: %w", err)
		}
		subs = append(subs, sub)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении строк подписок: %w", err)
	}

	return subs, nil
}

func (r *postgresRepository) CalculateTotalCost(ctx context.Context, userID uuid.UUID, serviceName *string, from, to time.Time) (int64, error) {
	query := `
		SELECT start_date, end_date, price
		FROM subscriptions
		WHERE user_id = $1
		  AND ($2::TEXT IS NULL OR service_name = $2)
		  AND start_date <= $3::DATE
		  AND (end_date IS NULL OR end_date >= $4::DATE)
	`
	rows, err := r.db.QueryContext(ctx, query, userID, serviceName, to, from)
	if err != nil {
		return 0, fmt.Errorf("не удалось выполнить запрос расчета стоимости: %w", err)
	}
	defer rows.Close()

	var totalCost int64
	for rows.Next() {
		var startDate model.YearMonth
		var endDate *model.YearMonth
		var price int

		if err := rows.Scan(&startDate, &endDate, &price); err != nil {
			return 0, fmt.Errorf("не удалось отсканировать подписку для расчета стоимости: %w", err)
		}

		subStart := startDate.Time()
		overlapStart := subStart
		if overlapStart.Before(from) {
			overlapStart = from
		}

		overlapEnd := to
		if endDate != nil && !endDate.IsZero() {
			subEnd := endDate.Time()
			if subEnd.Before(to) {
				overlapEnd = subEnd
			}
		}

		if !overlapStart.After(overlapEnd) {
			months := (overlapEnd.Year() - overlapStart.Year()) * 12 + int(overlapEnd.Month() - overlapStart.Month()) + 1
			totalCost += int64(months * price)
		}
	}

	if err = rows.Err(); err != nil {
		return 0, fmt.Errorf("ошибка при чтении строк для расчета стоимости: %w", err)
	}

	return totalCost, nil
}
