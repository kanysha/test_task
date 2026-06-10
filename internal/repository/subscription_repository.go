package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"subscriptions-service/internal/model"
)

var ErrNotFound = errors.New("subscription not found")

type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName string
	Limit       int
	Offset      int
}

type TotalFilter struct {
	From        time.Time
	To          time.Time
	UserID      *uuid.UUID
	ServiceName string
}

type SubscriptionRepository struct {
	db  *pgxpool.Pool
	log *slog.Logger
}

func NewSubscriptionRepository(db *pgxpool.Pool, log *slog.Logger) *SubscriptionRepository {
	return &SubscriptionRepository{
		db:  db,
		log: log,
	}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&sub.CreatedAt, &sub.UpdatedAt)
	if err != nil {
		r.log.Error("failed to create subscription", slog.String("error", err.Error()))
		return err
	}

	return nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	sub, err := scanSubscription(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		r.log.Error("failed to get subscription", slog.String("id", id.String()), slog.String("error", err.Error()))
		return nil, err
	}

	return sub, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *model.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $2,
			price = $3,
			user_id = $4,
			start_date = $5,
			end_date = $6,
			updated_at = NOW()
		WHERE id = $1
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&sub.CreatedAt, &sub.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		r.log.Error("failed to update subscription", slog.String("id", sub.ID.String()), slog.String("error", err.Error()))
		return err
	}

	return nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		r.log.Error("failed to delete subscription", slog.String("id", id.String()), slog.String("error", err.Error()))
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SubscriptionRepository) List(ctx context.Context, filter ListFilter) ([]model.Subscription, error) {
	args := make([]any, 0, 4)
	where := make([]string, 0, 2)

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		where = append(where, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.ServiceName != "" {
		args = append(args, "%"+filter.ServiceName+"%")
		where = append(where, fmt.Sprintf("service_name ILIKE $%d", len(args)))
	}

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
	`

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	args = append(args, filter.Limit)
	limitArg := len(args)
	args = append(args, filter.Offset)
	offsetArg := len(args)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", limitArg, offsetArg)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		r.log.Error("failed to list subscriptions", slog.String("error", err.Error()))
		return nil, err
	}
	defer rows.Close()

	subscriptions := make([]model.Subscription, 0)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			r.log.Error("failed to scan subscription", slog.String("error", err.Error()))
			return nil, err
		}
		subscriptions = append(subscriptions, *sub)
	}

	if err := rows.Err(); err != nil {
		r.log.Error("subscriptions rows error", slog.String("error", err.Error()))
		return nil, err
	}

	return subscriptions, nil
}

func (r *SubscriptionRepository) ListForTotal(ctx context.Context, filter TotalFilter) ([]model.Subscription, error) {
	args := []any{filter.To, filter.From}
	where := []string{
		"start_date <= $1",
		"(end_date IS NULL OR end_date >= $2)",
	}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		where = append(where, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.ServiceName != "" {
		args = append(args, filter.ServiceName)
		where = append(where, fmt.Sprintf("service_name = $%d", len(args)))
	}

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE ` + strings.Join(where, " AND ")

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		r.log.Error("failed to get subscriptions for total", slog.String("error", err.Error()))
		return nil, err
	}
	defer rows.Close()

	subscriptions := make([]model.Subscription, 0)
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			r.log.Error("failed to scan subscription for total", slog.String("error", err.Error()))
			return nil, err
		}
		subscriptions = append(subscriptions, *sub)
	}

	if err := rows.Err(); err != nil {
		r.log.Error("subscriptions total rows error", slog.String("error", err.Error()))
		return nil, err
	}

	return subscriptions, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubscription(row rowScanner) (*model.Subscription, error) {
	var sub model.Subscription
	var endDate sql.NullTime

	err := row.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if endDate.Valid {
		value := endDate.Time
		sub.EndDate = &value
	}

	return &sub, nil
}
