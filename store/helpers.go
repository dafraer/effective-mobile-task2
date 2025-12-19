package store

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrNoUpdatedFields = errors.New("no updated fields")

// buildListQuery builds query to list subscription records filtering by parameters
// It returns a query and args list
func buildListQuery(params *ListSubscriptionsParams) (string, []any, error) {
	if params == nil {
		return "", nil, fmt.Errorf("params struct passed is nil")
	}

	// Build query using strings.Builder write the arguments into args slice
	b := strings.Builder{}
	b.WriteString("SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions ")

	args := make([]any, 0, 6)
	conditions := make([]string, 0, 6)

	add := func(condition string, arg any) {
		args = append(args, arg)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	if params.ServiceName != nil {
		add("service_name = $%d", *params.ServiceName)
	}
	if params.Price != nil {
		add("price = $%d", *params.Price)
	}
	if params.UserID != nil {
		add("user_id = $%d", (*params).UserID.String())
	}
	if params.StartDate != nil {
		add("start_date = $%d", *params.StartDate)
	}
	if params.EndDate != nil {
		add("end_date = $%d", *params.EndDate)
	}

	if len(conditions) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(conditions, " AND "))
	}

	b.WriteString(" ORDER BY id;")
	return b.String(), args, nil
}

// buildUpdateQuery builds query for updating a subscription record in the database
func buildUpdateQuery(subscription *UpdateSubscriptionParams) (string, []any, error) {
	// Build query using strings.Builder write the arguments into args slice

	b := strings.Builder{}

	args := make([]any, 0, 6)
	fields := make([]string, 0, 6)

	add := func(field string, arg any) {
		args = append(args, arg)
		fields = append(fields, fmt.Sprintf(field, len(args)))
	}

	b.WriteString("UPDATE subscriptions SET ")
	if subscription.ServiceName != nil {
		add("service_name = $%d", *subscription.ServiceName)
	}
	if subscription.Price != nil {
		add("price = $%d", *subscription.Price)
	}
	if subscription.UserID != nil {
		add("user_id = $%d", (*subscription.UserID).UUID.String())
	}
	if subscription.StartDate != nil {
		add("start_date = $%d", *subscription.StartDate)
	}
	if subscription.EndDate != nil {
		add("end_date = $%d", *subscription.EndDate)
	}
	if len(args) == 0 {
		return "", nil, ErrNoUpdatedFields
	}
	b.WriteString(strings.Join(fields, ", "))

	b.WriteString(" WHERE id = $")
	b.WriteString(strconv.Itoa(len(args) + 1))
	b.WriteString(";")
	args = append(args, subscription.ID.UUID)
	return b.String(), args, nil
}

// buildTotalCostQuery builds a query for calculating total cost of all subscriptions over a certain period
func buildTotalCostQuery(filter *TotalCostFilter) (string, []any, error) {
	if filter == nil {
		return "", nil, fmt.Errorf("filter is nil")
	}
	// Build query using strings.Builder write the arguments into args slice
	argCnt := 3
	args := []any{filter.From, filter.To}
	b := strings.Builder{}

	b.WriteString("SELECT SUM(price) FROM subscriptions WHERE start_date >= $1 AND start_date <= $2")
	if filter.UserID != nil {
		b.WriteString("	AND user_id = $3")
		argCnt++
		args = append(args, (*filter.UserID).UUID)
	}
	if filter.ServiceName != nil {
		b.WriteString(" AND service_name = $")
		b.WriteString(strconv.Itoa(argCnt))
		args = append(args, *filter.ServiceName)
	}
	b.WriteString(";")
	return b.String(), args, nil
}
