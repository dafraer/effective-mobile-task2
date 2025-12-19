package api

import (
	"errors"

	"cloud.google.com/go/civil"
)

var (
	ErrDateOutOfRange     = errors.New("date out of range")
	ErrServiceNameIsEmpty = errors.New("service name is empty")
	ErrNegativePrice      = errors.New("price is negative")
)

func (s *Service) validateAddSubscriptionRequest(subscription *addSubscriptionRequest) error {
	if subscription.StartDate.Before(minDate) {
		return ErrDateOutOfRange
	}
	if subscription.EndDate != nil && subscription.EndDate.Before(subscription.StartDate) {
		return ErrDateOutOfRange
	}
	if subscription.ServiceName == "" {
		return ErrServiceNameIsEmpty
	}
	if subscription.Price < 0 {
		return ErrNegativePrice
	}
	return nil
}

func (s *Service) validateTotalCostRequest(from, to civil.Date) error {
	if from.Before(minDate) || to.Before(from) {
		return ErrDateOutOfRange
	}
	return nil
}
