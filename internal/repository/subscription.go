package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Krchnk/EM_go/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SubscriptionRepository provides CRUDL and cost-aggregation operations.
type SubscriptionRepository struct {
	db *pgxpool.Pool
}

// New creates a new SubscriptionRepository.
func New(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Create inserts a new subscription and returns it.
func (r *SubscriptionRepository) Create(ctx context.Context, s *model.Subscription) (*model.Subscription, error) {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	row := r.db.QueryRow(ctx, query, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate)
	return scanSubscription(row)
}

// GetByID fetches a subscription by its primary key.
func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE id = $1`

	row := r.db.QueryRow(ctx, query, id)
	sub, err := scanSubscription(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get by id: %w", err)
	}
	return sub, nil
}

// Update replaces all fields of a subscription.
func (r *SubscriptionRepository) Update(ctx context.Context, id uuid.UUID, s *model.Subscription) (*model.Subscription, error) {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`

	row := r.db.QueryRow(ctx, query, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate, id)
	sub, err := scanSubscription(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update: %w", err)
	}
	return sub, nil
}

// Delete removes a subscription by ID. Returns ErrNotFound if it does not exist.
func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	ct, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// List fetches subscriptions with optional filters.
func (r *SubscriptionRepository) List(ctx context.Context, f model.ListFilter) ([]*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE 1=1`

	args := []any{}
	argIdx := 1

	if f.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *f.UserID)
		argIdx++
	}
	if f.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIdx)
		args = append(args, "%"+*f.ServiceName+"%")
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	defer rows.Close()

	var subs []*model.Subscription
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		subs = append(subs, sub)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return subs, nil
}

// TotalCost calculates the sum of subscription prices for the given period.
// A subscription is counted if it overlaps [from, to] interval (inclusive, month granularity).
// end_date NULL means the subscription is still active.
func (r *SubscriptionRepository) TotalCost(ctx context.Context, f model.CostFilter) (int, error) {
	// Period: from = first day of "from" month, to = last day of "to" month.
	periodEnd := lastDayOfMonth(f.To)

	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE start_date <= $1
		  AND (end_date IS NULL OR end_date >= $2)`

	args := []any{periodEnd, f.From}
	argIdx := 3

	if f.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *f.UserID)
		argIdx++
	}
	if f.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIdx)
		args = append(args, "%"+*f.ServiceName+"%")
		argIdx++
	}

	var total int
	if err := r.db.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("total cost: %w", err)
	}
	return total, nil
}

// --- helpers ---

// ErrNotFound is returned when a subscription is not found.
var ErrNotFound = fmt.Errorf("subscription not found")

type scannable interface {
	Scan(dest ...any) error
}

func scanSubscription(row scannable) (*model.Subscription, error) {
	var s model.Subscription
	var endDate *time.Time
	err := row.Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&endDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.EndDate = endDate
	return &s, nil
}

func lastDayOfMonth(t time.Time) time.Time {
	// First day of the next month minus one day
	firstNext := time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
	return firstNext.AddDate(0, 0, -1)
}
