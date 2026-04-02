package sub_repository

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go-starter/internal/core/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *repo {
	return &repo{pool: pool}
}

func (r *repo) Create(ctx context.Context, s *domain.Subscription) (*domain.Subscription, error) {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	`
	var sub domain.Subscription
	err := r.pool.QueryRow(ctx, query,
		s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate,
	).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		slog.Error("repository: create subscription", slog.String("error", err.Error()))
		return nil, fmt.Errorf("create subscription: %w", err)
	}
	return &sub, nil
}

func (r *repo) GetByID(ctx context.Context, id int) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`
	var sub domain.Subscription
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		if err != pgx.ErrNoRows {
			slog.Error("repository: get subscription", slog.Int("id", id), slog.String("error", err.Error()))
		}
		return nil, err
	}
	return &sub, nil
}

func (r *repo) Update(ctx context.Context, s *domain.Subscription) (*domain.Subscription, error) {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, start_date = $3, end_date = $4, updated_at = now()
		WHERE id = $5
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	`
	var sub domain.Subscription
	err := r.pool.QueryRow(ctx, query,
		s.ServiceName, s.Price, s.StartDate, s.EndDate, s.ID,
	).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		if err != pgx.ErrNoRows {
			slog.Error("repository: update subscription", slog.Int("id", s.ID), slog.String("error", err.Error()))
		}
		return nil, err
	}
	return &sub, nil
}

func (r *repo) Delete(ctx context.Context, id int) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		slog.Error("repository: delete subscription", slog.Int("id", id), slog.String("error", err.Error()))
		return fmt.Errorf("delete subscription: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *repo) List(ctx context.Context, userID, serviceName string) ([]*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, userID)
		argIdx++
	}
	if serviceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argIdx)
		args = append(args, serviceName)
		argIdx++
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		slog.Error("repository: list subscriptions", slog.String("error", err.Error()))
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var result []*domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		if err := rows.Scan(
			&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
			&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			slog.Error("repository: scan subscription row", slog.String("error", err.Error()))
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		result = append(result, &sub)
	}
	return result, rows.Err()
}

func (r *repo) TotalCost(ctx context.Context, start, end time.Time, userID, serviceName string) (int64, error) {
	query := `
		SELECT COALESCE(SUM(
			price * (
				(EXTRACT(YEAR  FROM LEAST(COALESCE(end_date, $2), $2))::int -
				 EXTRACT(YEAR  FROM GREATEST(start_date, $1))::int) * 12 +
				 EXTRACT(MONTH FROM LEAST(COALESCE(end_date, $2), $2))::int -
				 EXTRACT(MONTH FROM GREATEST(start_date, $1))::int + 1
			)
		), 0)::bigint
		FROM subscriptions
		WHERE start_date <= $2
		  AND (end_date IS NULL OR end_date >= $1)
	`
	args := []interface{}{start, end}
	argIdx := 3

	if userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, userID)
		argIdx++
	}
	if serviceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argIdx)
		args = append(args, serviceName)
		argIdx++
	}

	var total int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		slog.Error("repository: total cost", slog.String("error", err.Error()))
		return 0, fmt.Errorf("total cost: %w", err)
	}
	return total, nil
}
