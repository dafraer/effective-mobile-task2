package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/dafraer/effective-mobile-task/ids"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

var ErrSubscriptionNotFound = errors.New("not found")

type Storer interface {
	AddSubscription(ctx context.Context, subscription *Subscription) (ids.SubscriptionID, error)
	GetSubscription(ctx context.Context, id ids.SubscriptionID) (*Subscription, error)
	DeleteSubscription(ctx context.Context, id ids.SubscriptionID) error
	UpdateSubscription(ctx context.Context, subscription *UpdateSubscriptionParams) error
	ListSubscriptions(ctx context.Context, params *ListSubscriptionsParams) ([]*Subscription, error)
	TotalCost(ctx context.Context, filter *TotalCostFilter) (int64, error)
}

type Store struct {
	db     *sql.DB
	logger *zap.SugaredLogger
}

func New(db *sql.DB, logger *zap.SugaredLogger) Storer {
	return &Store{
		db:     db,
		logger: logger,
	}
}

// AddSubscription adds subscription to the database and returns id
func (s *Store) AddSubscription(ctx context.Context, subscription *Subscription) (ids.SubscriptionID, error) {
	s.logger.Debugw("AddSubscription called", "service_name", subscription.ServiceName, "price", subscription.Price, "user_id", subscription.UserID)

	if subscription.ID.UUID == uuid.Nil {
		subscription.ID = ids.SubscriptionID{UUID: uuid.New()}
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5, $6);",
		subscription.ID.UUID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID.UUID,
		subscription.StartDate,
		subscription.EndDate)
	s.logger.Debugw("Added subscription", "id", subscription.ID.UUID)
	return subscription.ID, err
}

// GetSubscription returns subscription by id
func (s *Store) GetSubscription(ctx context.Context, id ids.SubscriptionID) (*Subscription, error) {
	s.logger.Debugw("GetSubscription called", "id", id)
	var subscription Subscription
	err := s.db.QueryRowContext(ctx, "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1;", id.UUID).
		Scan(&subscription.ID.UUID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID.UUID,
			&subscription.StartDate,
			&subscription.EndDate)
	if err != nil {
		return nil, err
	}
	s.logger.Debugw("Got subscription", "subscription", subscription)
	return &subscription, nil
}

// DeleteSubscription deletes subscription from the database by id
func (s *Store) DeleteSubscription(ctx context.Context, id ids.SubscriptionID) error {
	s.logger.Debugw("DeleteSubscription called", "id", id.String())
	res, err := s.db.ExecContext(ctx, "DELETE FROM subscriptions WHERE id = $1;", id.String())
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrSubscriptionNotFound
	}
	return nil
}

// UpdateSubscription updates non nil fields set in SubscriptionUpdate
func (s *Store) UpdateSubscription(ctx context.Context, subscription *UpdateSubscriptionParams) error {
	s.logger.Debugw("UpdateSubscription called", "id", *subscription.ID)
	query, args, err := buildUpdateQuery(subscription)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrSubscriptionNotFound
	}
	return err
}

// ListSubscriptions get all subscriptions that fit specified parameters
func (s *Store) ListSubscriptions(ctx context.Context, params *ListSubscriptionsParams) ([]*Subscription, error) {
	s.logger.Debugw("ListSubscriptions called")
	query, args, err := buildListQuery(params)
	if err != nil {
		return nil, err
	}
	s.logger.Debugw("Built list subscriptions query", "query", query, "args", args)

	//Get subscription records from the database
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	defer func() {
		if err := rows.Close(); err != nil {
			s.logger.Errorw("Error closing rows")
		}
	}()

	//Create a slice of subscriptions and scan rows
	subscriptions := make([]*Subscription, 0)

	for rows.Next() {
		var s Subscription
		if err := rows.Scan(&s.ID.UUID, &s.ServiceName, &s.Price, &s.UserID.UUID, &s.StartDate, &s.EndDate); err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, &s)
	}
	s.logger.Debugw("Received subscriptions from the database", "subscriptions", subscriptions)

	return subscriptions, nil
}

// TotalCost calculates total cost of all subscriptions over a period of time
// Request may be filtered by userID and serviceName
func (s *Store) TotalCost(ctx context.Context, filter *TotalCostFilter) (int64, error) {
	if filter.To.Before(filter.From) {
		return 0, fmt.Errorf("selected time period is negative")
	}

	s.logger.Debugw("TotalCost called")

	// Build query
	query, args, err := buildTotalCostQuery(filter)
	if err != nil {
		return 0, err
	}

	var totalCost *int64
	err = s.db.QueryRowContext(ctx, query, args...).Scan(&totalCost)
	if err != nil {
		return 0, err
	}
	if totalCost == nil {
		return 0, nil
	}
	return *totalCost, nil
}
