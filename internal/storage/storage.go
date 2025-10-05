package storage

import (
	"WB_L2_17/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

type Storage struct {
	pool *pgxpool.Pool
	db   *sql.DB // For migrations
}

func NewStorage(dsn string) (*Storage, error) {
	const op = "storage.NewStorage"

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	db := stdlib.OpenDBFromPool(pool)
	if err := runMigrations(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	storage := &Storage{pool: pool, db: db}

	return storage, nil
}

// StartCleanup launches a periodic cleanup that archives old events every interval.
// For simplicity we delete events older than cutoff; in real-world, move to archive table.
func (c *Storage) StartCleanup(ctx context.Context, interval time.Duration, retentionDays int) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cutoff := time.Now().AddDate(0, 0, -retentionDays)
				// delete events older than cutoff
				_, _ = c.pool.Exec(ctx, "DELETE FROM events WHERE date < $1", cutoff)
			case <-ctx.Done():
				return
			}
		}
	}()
}

// CreateEvent adds a new event to the storage
func (c *Storage) CreateEvent(ctx context.Context, e models.CreateEventRequest) error {
	const op = "storage.CreateEvent"
	eventDate, err := time.Parse("2006-01-02", e.Date)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	if _, err = c.pool.Exec(ctx, "INSERT INTO events (user_id, date, title, text) VALUES ($1, $2, $3, $4)", e.UserID, eventDate, e.Title, e.Text); err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

// UpdateEvent updates an existing event in the storage
func (c *Storage) UpdateEvent(ctx context.Context, e models.UpdateEventRequest) error {
	const op = "storage.UpdateEvent"
	eventDate, err := time.Parse("2006-01-02", e.Date)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	tag, execErr := c.pool.Exec(ctx, "UPDATE events SET title = $1, text = $2 WHERE user_id = $3 AND date = $4", e.Title, e.Text, e.UserID, eventDate)
	if execErr != nil {
		return fmt.Errorf("%s: %v", op, execErr)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("event not found")
	}
	return nil
}

// DeleteEvent deletes an existing event from the storage
func (c *Storage) DeleteEvent(ctx context.Context, e models.DeleteEventRequest) error {
	const op = "storage.DeleteEvent"
	// Prefer delete by id if provided, otherwise by (user_id, date)
	if e.ID != 0 {
		tag, err := c.pool.Exec(ctx, "DELETE FROM events WHERE id = $1", e.ID)
		if err != nil {
			return fmt.Errorf("%s: %v", op, err)
		}
		if tag.RowsAffected() == 0 {
			return errors.New("event not found")
		}
		return nil
	}
	eventDate, err := time.Parse("2006-01-02", e.Date)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	tag, execErr := c.pool.Exec(ctx, "DELETE FROM events WHERE user_id = $1 AND date = $2", e.UserID, eventDate)
	if execErr != nil {
		return fmt.Errorf("%s: %v", op, execErr)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("event not found")
	}
	return nil
}

// GetEventsForPeriod gets events for a specific period
func (c *Storage) GetEventsForPeriod(ctx context.Context, e models.EventsForPeriodRequest) ([]models.Event, error) {
	const op = "storage.GetEventsForPeriod"
	startDate, err := time.Parse("2006-01-02", e.StartDate)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	endDate, err := time.Parse("2006-01-02", e.EndDate)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	rows, err := c.pool.Query(ctx, "SELECT id, user_id, date, title, text FROM events WHERE user_id = $1 AND date BETWEEN $2 AND $3 ORDER BY date ASC, id ASC", e.UserID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	defer rows.Close()

	events := []models.Event{}
	for rows.Next() {
		var e models.Event
		if err = rows.Scan(&e.ID, &e.UserID, &e.Date, &e.Title, &e.Text); err != nil {
			return nil, fmt.Errorf("%s: %v", op, err)
		}
		events = append(events, e)
	}
	return events, nil
}
