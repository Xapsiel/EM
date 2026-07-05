package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	ErrNotFound = errors.New("подписка не найдена")
)

func NewPostgresDB(host, port, user, password, dbname, sslmode string) (*sql.DB, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, password, host, port, dbname, sslmode)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть соединение с БД: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("не удалось отправить пинг базе данных: %w", err)
	}

	return db, nil
}

func RunMigrations(db *sql.DB, upMigrationPath string) error {
	content, err := os.ReadFile(upMigrationPath)
	if err != nil {
		return fmt.Errorf("не удалось прочитать файл миграции %s: %w", upMigrationPath, err)
	}

	_, err = db.Exec(string(content))
	if err != nil {
		return fmt.Errorf("не удалось выполнить скрипт миграции: %w", err)
	}

	return nil
}
