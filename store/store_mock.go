package store

import (
	"context"
	"time"

	"cloud.google.com/go/civil"
	"github.com/dafraer/effective-mobile-task/ids"
	"github.com/google/uuid"
)

type MockStore struct {
}

func NewMockStore() Storer {
	return &MockStore{}
}

func (m *MockStore) GetSubscription(ctx context.Context, id ids.SubscriptionID) (*Subscription, error) {
	respUUID, err := uuid.Parse("4efdf076-e7c3-4d2c-bdaf-290c552e3a7e")
	if err != nil {
		return nil, err
	}
	return &Subscription{
		ID:          id,
		ServiceName: "test",
		Price:       100,
		UserID:      ids.UserID{UUID: respUUID},
		StartDate:   civil.Date{2020, time.April, 1},
		EndDate:     &civil.Date{2025, time.April, 1},
	}, nil
}

func (m *MockStore) AddSubscription(ctx context.Context, subscription *Subscription) (ids.SubscriptionID, error) {
	return ids.SubscriptionID{uuid.New()}, nil
}

func (m *MockStore) DeleteSubscription(ctx context.Context, id ids.SubscriptionID) error {
	return nil
}

func (m *MockStore) UpdateSubscription(ctx context.Context, subscription *UpdateSubscriptionParams) error {
	if subscription.ServiceName == nil && subscription.Price == nil && subscription.UserID == nil && subscription.StartDate == nil && subscription.EndDate == nil {
		return ErrNoUpdatedFields
	}
	return nil
}

func (m *MockStore) ListSubscriptions(ctx context.Context, params *ListSubscriptionsParams) ([]*Subscription, error) {
	return []*Subscription{
		{
			ServiceName: "test_service",
			Price:       100,
			UserID:      ids.UserID{},
			StartDate:   civil.Date{2020, time.April, 1},
			EndDate:     &civil.Date{2025, time.April, 1},
		},
	}, nil
}

func (m *MockStore) TotalCost(ctx context.Context, filter *TotalCostFilter) (int64, error) {
	return 100, nil
}
