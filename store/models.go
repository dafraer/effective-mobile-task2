package store

import (
	"cloud.google.com/go/civil"
	"github.com/dafraer/effective-mobile-task/ids"
)

// UpdateSubscriptionParams allow to update specific fields only
type UpdateSubscriptionParams struct {
	ID          *ids.SubscriptionID
	ServiceName *string
	Price       *int64
	UserID      *ids.UserID
	StartDate   *civil.Date
	EndDate     *civil.Date
}

// ListSubscriptionsParams allow to filter specific fields only
type ListSubscriptionsParams struct {
	ServiceName *string
	Price       *int64
	UserID      *ids.UserID
	StartDate   *civil.Date
	EndDate     *civil.Date
}

type Subscription struct {
	ID          ids.SubscriptionID
	ServiceName string
	Price       int64
	UserID      ids.UserID
	StartDate   civil.Date
	EndDate     *civil.Date
}

type TotalCostFilter struct {
	From        civil.Date
	To          civil.Date
	UserID      *ids.UserID
	ServiceName *string
}
