package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"cloud.google.com/go/civil"
	"github.com/dafraer/effective-mobile-task/ids"
	"github.com/dafraer/effective-mobile-task/store"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

var (
	minDate = civil.Date{Year: 2000, Month: time.January, Day: 1}
)

type Service struct {
	logger *zap.SugaredLogger
	db     store.Storer
}

// New returns a new service instance
func New(logger *zap.SugaredLogger, db store.Storer) *Service {
	return &Service{
		logger: logger,
		db:     db,
	}
}

// Run runs the service
func (s *Service) Run(ctx context.Context, port string) error {
	//Create a new http server
	srv := &http.Server{
		Addr:        port,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	//REST routes
	// /subscription CRUDL operations on subscription records POST-create GET-read/list PATCH-update DELETE-delete
	// /sum - returns total cost of all subscriptions over for the selected period with filtering by id and service_name
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)
	http.HandleFunc("POST /subscriptions", s.addSubscription)
	http.HandleFunc("GET /subscriptions/{id}", s.getSubscription)
	http.HandleFunc("PATCH /subscriptions/{id}", s.updateSubscription)
	http.HandleFunc("DELETE /subscriptions/{id}", s.deleteSubscription)
	http.HandleFunc("GET /subscriptions", s.listSubscriptions)
	http.HandleFunc("GET /total_cost", s.totalCost)

	//Create a channel to listen for errors
	ch := make(chan error)

	//Run the server in a separate goroutine
	go func() {
		defer close(ch)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			ch <- err
			return
		}
		ch <- nil
	}()
	s.logger.Infow("Service is running")
	//Wait for the context to be done or for an error to occur and shutdown the server
	select {
	case <-ctx.Done():
		if err := srv.Shutdown(context.Background()); err != nil {
			return err
		}
		err := <-ch
		if err != nil {
			return err
		}
	case err := <-ch:
		return err
	}
	return nil
}

type addSubscriptionRequest struct {
	ServiceName string      `json:"service_name"`
	Price       int64       `json:"price"`
	UserID      string      `json:"user_id"`
	StartDate   civil.Date  `json:"start_date" swaggertype:"string" example:"2026-07-01"`
	EndDate     *civil.Date `json:"end_date,omitempty" swaggertype:"string" example:"2026-07-01"`
}

type addSubscriptionResponse struct {
	SubscriptionID string `json:"id"`
}

// addSubscription adds subscription provided by user
// @Summary     Create subscription
// @Description Creates a new subscription record and returns generated id.
// @Tags        Subscriptions
// @UUID          add-subscription
// @Accept      json
// @Produce     json
// @Produce     plain
// @Param       subscription  body      addSubscriptionRequest  true  "Subscription to create"
// @Success     200           {object}  addSubscriptionResponse "Created subscription id"
// @Failure     400           {string}  string                  "Bad Request (invalid JSON, invalid user_id, missing required fields, or invalid start_date)"
// @Failure     500           {string}  string                  "Internal Server Error"
// @Router      /subscriptions [post]
func (s *Service) addSubscription(w http.ResponseWriter, r *http.Request) {
	logger := s.logger.With("endpoint", r.URL.Path)

	//Parse the request body
	var subscription addSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&subscription); err != nil {
		writeError(w, logger, http.StatusBadRequest, "Error decoding json", zap.Error(err))
		return
	}

	logger.Debugw("Request to /subscription", "body", subscription)
	userID, err := ids.UserIDFromString(subscription.UserID)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "Error parsing user_id", zap.Error(err))
		return
	}

	if err := s.validateAddSubscriptionRequest(&subscription); err != nil {
		writeError(w, logger, http.StatusBadRequest, "Error validating request", zap.Error(err))
		return
	}

	id, err := s.db.AddSubscription(
		r.Context(),
		&store.Subscription{
			ServiceName: subscription.ServiceName,
			Price:       subscription.Price,
			UserID:      userID,
			StartDate:   subscription.StartDate,
			EndDate:     subscription.EndDate})
	if err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error adding subscription to the db", zap.Error(err))
		return
	}

	//Write the id as a response
	if err := writeJsonResponse(w, logger, addSubscriptionResponse{id.String()}); err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error marshalling response", zap.Error(err))
		return
	}
}

type getSubscriptionResponse struct {
	ID          string      `json:"id"`
	ServiceName string      `json:"service_name"`
	Price       int64       `json:"price"`
	UserID      string      `json:"user_id"`
	StartDate   civil.Date  `json:"start_date" swaggertype:"string" example:"2026-07-01"`
	EndDate     *civil.Date `json:"end_date,omitempty" swaggertype:"string" example:"2026-07-01"`
}

// getSubscription returns a subscription record by id
// @Summary     Get subscription by id
// @Description Returns a single subscription record.
// @Tags        Subscriptions
// @UUID          get-subscription
// @Produce     json
// @Produce     plain
// @Param       id  path      string  true  "Subscription UUID"
// @Success     200 {object}  getSubscriptionResponse "Subscription record"
// @Failure     400 {string}  string "Bad Request (invalid id format)"
// @Failure     404 {string}  string "Not Found (subscription not found)"
// @Failure     500 {string}  string "Internal Server Error"
// @Router      /subscriptions/{id} [get]
func (s *Service) getSubscription(w http.ResponseWriter, r *http.Request) {
	//Parse path parameters
	strID := r.PathValue("id")
	logger := s.logger.With("endpoint", r.URL.Path)
	logger.Debugw("getSubscription called", "id", strID)
	//Parse id
	id, err := ids.SubscriptionIDFromString(strID)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "Incorrect UUID format")
		return
	}

	subscription, err := s.db.GetSubscription(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, logger, http.StatusNotFound, "subscription not found", zap.Error(err))
			return
		}
		writeError(w, logger, http.StatusInternalServerError, "Error getting subscription from the store", zap.Error(err))
		return
	}

	if err := writeJsonResponse(w, logger, &getSubscriptionResponse{
		ID:          subscription.ID.String(),
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID.String(),
		StartDate:   subscription.StartDate,
		EndDate:     subscription.EndDate}); err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error marshalling response", zap.Error(err))
		return
	}
}

type updateSubscriptionRequest struct {
	ServiceName *string     `json:"service_name,omitempty"`
	Price       *int64      `json:"price,omitempty"`
	UserID      *string     `json:"user_id,omitempty"`
	StartDate   *civil.Date `json:"start_date" swaggertype:"string" example:"2026-07-01"`
	EndDate     *civil.Date `json:"end_date,omitempty" swaggertype:"string" example:"2026-07-01"`
}

// updateSubscription updates subscription record by id in the url path
// @Summary     Update subscription
// @Description Partially updates a subscription record. Only provided JSON fields are updated.
// @Tags        Subscriptions
// @UUID          update-subscription
// @Accept      json
// @Produce     plain
// @Param       id            path  string                      true  "Subscription UUID"
// @Param       subscription   body  updateSubscriptionRequest true  "Fields to update"
// @Success     204           "No Content"
// @Failure     400           {string} string                 "Bad Request (invalid id, invalid JSON, invalid user_id, or no fields to update)"
// @Failure     500           {string} string                 "Internal Server Error"
// Failure      404           {string} string                 "Subscription not found"
// @Router      /subscriptions/{id} [patch]
func (s *Service) updateSubscription(w http.ResponseWriter, r *http.Request) {
	logger := s.logger.With("endpoint", r.URL.Path)

	//Parse the path parameters and body
	strID := r.PathValue("id")

	//Parse id
	id, err := ids.SubscriptionIDFromString(strID)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "Incorrect UUID format")
		return
	}

	var updateRequest updateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&updateRequest); err != nil {
		writeError(w, logger, http.StatusBadRequest, "Error decoding json", zap.Error(err))
		return
	}
	logger.Debugw("Call to updateSubscription", "id", id, "body", updateRequest)

	updateParams := store.UpdateSubscriptionParams{
		ID:          &id,
		ServiceName: updateRequest.ServiceName,
		Price:       updateRequest.Price,
		StartDate:   updateRequest.StartDate,
		EndDate:     updateRequest.EndDate,
	}
	if updateRequest.UserID != nil {
		userID, err := ids.UserIDFromString(*updateRequest.UserID)
		if err != nil {
			writeError(w, logger, http.StatusBadRequest, "Error parsing user_id", zap.Error(err))
			return
		}
		updateParams.UserID = &userID
	}

	if err := s.db.UpdateSubscription(r.Context(), &updateParams); err != nil {
		if errors.Is(err, store.ErrNoUpdatedFields) {
			writeError(w, logger, http.StatusBadRequest, "Error updating subscription", zap.Error(err))
			return
		}
		if errors.Is(err, store.ErrSubscriptionNotFound) {
			writeError(w, logger, http.StatusNotFound, "Subscription not found", zap.Error(err))
			return
		}
		writeError(w, logger, http.StatusInternalServerError, "Error updating subscription", zap.Error(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// deleteSubscription deletes subscription by id in the path
// @Summary     Delete subscription
// @Description Deletes a subscription record by id.
// @Tags        Subscriptions
// @UUID          delete-subscription
// @Produce     plain
// @Param       id  path      string  true  "Subscription UUID"
// @Success 204 "No Content"
// @Failure     400 {string}  string "Bad Request (invalid id)"
// @Failure     500 {string}  string "Internal Server Error"
// @Failure     404 {string}  string "Subscription not found"
// @Router      /subscriptions/{id} [delete]
func (s *Service) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	logger := s.logger.With("endpoint", r.URL.Path)
	strID := r.PathValue("id")
	logger.Debugw("deleteSubscription called", "id", strID)

	id, err := ids.SubscriptionIDFromString(strID)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "Incorrect UUID format", zap.Error(err))
		return
	}

	if err := s.db.DeleteSubscription(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrSubscriptionNotFound) {
			writeError(w, logger, http.StatusNotFound, "subscription not found", zap.Error(err))
			return
		}
		writeError(w, logger, http.StatusInternalServerError, "Error deleting subscription", zap.Error(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type totalCostResponse struct {
	TotalCost int64 `json:"total_cost"`
}

// totalCost calculates total cost of all subscriptions for a certain period.
// It allows to optionally filter results by service name or user id
// @Summary     Get total cost
// @Description Calculates total cost of subscriptions for the given period, optionally filtered by service name and/or user id.
// @Tags        Subscriptions
// @UUID          total-cost
// @Produce     json
// @Produce     plain
// @Param       from          query     string true  "Start date (YYYY-MM-DD)"
// @Param       to            query     string true  "End date (YYYY-MM-DD)"
// @Param       service_name  query     string false "Filter by service name"
// @Param       user_id       query     string false "Filter by user id (UUID)"
// @Success     200           {object}  totalCostResponse "Total cost"
// @Failure     400           {string}  string "Bad Request (invalid dates, invalid user_id, or invalid time range)"
// @Failure     500           {string}  string "Internal Server Error"
// @Router      /total_cost [get]
func (s *Service) totalCost(w http.ResponseWriter, r *http.Request) {
	logger := s.logger.With("endpoint", r.URL.Path)
	query := r.URL.Query()
	from := query.Get("from")
	to := query.Get("to")
	serviceName := query.Get("service_name")
	userID := query.Get("user_id")

	var fromDate, toDate civil.Date

	fromDate, err := civil.ParseDate(from)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "Error parsing from date", zap.Error(err))
		return
	}

	toDate, err = civil.ParseDate(to)
	if err != nil {
		writeError(w, logger, http.StatusBadRequest, "Error parsing to date", zap.Error(err))
		return
	}

	totalCostFilter := &store.TotalCostFilter{
		From: fromDate,
		To:   toDate,
	}

	if serviceName != "" {
		totalCostFilter.ServiceName = &serviceName
	}
	if userID != "" {
		totalUserID, err := ids.UserIDFromString(userID)
		if err != nil {
			writeError(w, logger, http.StatusBadRequest, "Error parsing to userID", zap.Error(err))
			return
		}
		totalCostFilter.UserID = &totalUserID
	}

	if err := s.validateTotalCostRequest(totalCostFilter.From, totalCostFilter.To); err != nil {
		writeError(w, logger, http.StatusBadRequest, "Invalid time range", "error", err)
		return
	}

	//Get total cost
	totalCost, err := s.db.TotalCost(r.Context(), totalCostFilter)
	if err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error getting total cost", zap.Error(err))
		return
	}
	if err := writeJsonResponse(w, logger, totalCostResponse{TotalCost: totalCost}); err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error marshalling response", zap.Error(err))
	}
}

type listSubscriptionsResponse struct {
	ID          string      `json:"id"`
	ServiceName string      `json:"service_name"`
	Price       int64       `json:"price"`
	UserID      string      `json:"user_id"`
	StartDate   civil.Date  `json:"start_date" swaggertype:"string" example:"2026-07-01"`
	EndDate     *civil.Date `json:"end_date,omitempty" swaggertype:"string" example:"2026-07-01"`
}

// listSubscriptions lists all subscriptions that fit the filter
// @Summary     List subscriptions
// @Description Returns subscriptions filtered by optional query parameters.
// @Tags        Subscriptions
// @UUID          list-subscriptions
// @Produce     json
// @Produce     plain
// @Param       service_name  query     string false "Filter by service name"
// @Param       price         query     int    false "Filter by exact price"
// @Param       user_id       query     string false "Filter by user id (UUID)"
// @Param       start_date    query     string false "Filter by start date (YYYY-MM-DD)"
// @Param       end_date      query     string false "Filter by end date (YYYY-MM-DD)"
// @Success     200           {array}  listSubscriptionsResponse "List of subscriptions"
// @Failure     400           {string} string "Bad Request (invalid query parameter value or format)"
// @Failure     500           {string} string "Internal Server Error"
// @Router      /subscriptions [get]
func (s *Service) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	logger := s.logger.With("endpoint", r.URL.Path)
	query := r.URL.Query()
	logger.Debugw("Call to listSubscriptions", "query", query)

	//Parse url query
	params := &store.ListSubscriptionsParams{}

	serviceName := query.Get("service_name")
	if serviceName != "" {
		params.ServiceName = &serviceName
	}
	priceStr := query.Get("price")
	if priceStr != "" {
		price, err := strconv.ParseInt(priceStr, 10, 64)
		if err != nil {
			writeError(w, logger, http.StatusBadRequest, "Error parsing price", zap.Error(err))
			return
		}
		if price != 0 {
			params.Price = &price
		}
	}

	userIDStr := query.Get("user_id")
	if userIDStr != "" {
		userID, err := ids.UserIDFromString(userIDStr)
		if err != nil {
			writeError(w, logger, http.StatusBadRequest, "Error parsing user_id", zap.Error(err))
			return
		}
		params.UserID = &userID
	}

	startDateStr := query.Get("start_date")
	if startDateStr != "" {
		startDate, err := civil.ParseDate(startDateStr)
		if err != nil {
			writeError(w, logger, http.StatusBadRequest, "Error parsing start date", zap.Error(err))
			return
		}
		params.StartDate = &startDate
	}

	endDateStr := query.Get("end_date")
	if endDateStr != "" {
		endDate, err := civil.ParseDate(endDateStr)
		if err != nil {
			writeError(w, logger, http.StatusBadRequest, "Error parsing end date", zap.Error(err))
			return
		}
		params.EndDate = &endDate
	}

	logger.Debugw("Parameters set", "params", params)

	//Get subscriptions from db
	subscriptions, err := s.db.ListSubscriptions(r.Context(), params)
	if err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error getting subscriptions", zap.Error(err))
		return
	}
	response := make([]listSubscriptionsResponse, len(subscriptions))
	for i, s := range subscriptions {
		response[i] = listSubscriptionsResponse{
			ID:          s.ID.String(),
			ServiceName: s.ServiceName,
			Price:       s.Price,
			UserID:      s.UserID.String(),
			StartDate:   s.StartDate,
			EndDate:     s.EndDate,
		}
	}

	if err := writeJsonResponse(w, logger, response); err != nil {
		writeError(w, logger, http.StatusInternalServerError, "Error marshalling response", zap.Error(err))
		return
	}
}
