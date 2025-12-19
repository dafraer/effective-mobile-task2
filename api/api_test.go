package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"cloud.google.com/go/civil"
	"github.com/dafraer/effective-mobile-task/ids"
	"github.com/dafraer/effective-mobile-task/store"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

func initServer(t *testing.T) *httptest.Server {
	//Create logger
	logger, err := zap.NewDevelopment()
	require.NoError(t, err)
	sugar := logger.Sugar()
	//Create new server for testing
	s := New(sugar, store.NewMockStore())

	//Create test server
	mux := http.NewServeMux()
	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("POST /subscriptions", s.addSubscription)
	mux.HandleFunc("GET /subscriptions/{id}", s.getSubscription)
	mux.HandleFunc("PATCH /subscriptions/{id}", s.updateSubscription)
	mux.HandleFunc("DELETE /subscriptions/{id}", s.deleteSubscription)
	mux.HandleFunc("GET /subscriptions", s.listSubscriptions)
	mux.HandleFunc("/total_cost", s.totalCost)

	return httptest.NewServer(mux)
}

func TestAddSubscription(t *testing.T) {
	//Initialize the server
	server := initServer(t)

	//Make a correct POST request
	requestBody := addSubscriptionRequest{
		ServiceName: "test",
		Price:       100,
		UserID:      uuid.New().String(),
		StartDate:   civil.Date{2020, time.April, 1},
	}
	body, err := json.Marshal(requestBody)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions", server.URL), bytes.NewReader(body))
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	//Check that status code is 200
	require.Equal(t, http.StatusOK, resp.StatusCode, fmt.Sprintf("expected 200 but got %d", resp.StatusCode))

	//Check that response has correct id
	var id addSubscriptionResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&id))
	_, err = ids.SubscriptionIDFromString(id.SubscriptionID)
	require.NoError(t, err)

	//Close response body
	require.NoError(t, resp.Body.Close())

	//Test that date before minDate fails
	requestBody = addSubscriptionRequest{
		ServiceName: "test",
		Price:       100,
		UserID:      uuid.New().String(),
		StartDate:   minDate.AddMonths(-10),
	}
	body, err = json.Marshal(requestBody)
	require.NoError(t, err)
	req, err = http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions", server.URL), bytes.NewReader(body))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)

	//Check that status code is 400
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Test that a request with empty serviceName fails
	requestBody = addSubscriptionRequest{
		ServiceName: "",
		Price:       100,
		UserID:      uuid.New().String(),
		StartDate:   civil.Date{2020, time.April, 1},
	}
	body, err = json.Marshal(requestBody)
	require.NoError(t, err)
	req, err = http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions", server.URL), bytes.NewReader(body))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)

	//Check that status code is 400
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Test that request with empty UserID field fail
	requestBody = addSubscriptionRequest{
		ServiceName: "text",
		Price:       100,
		UserID:      "",
		StartDate:   civil.Date{2020, time.April, 1},
	}
	body, err = json.Marshal(requestBody)
	require.NoError(t, err)
	req, err = http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions", server.URL), bytes.NewReader(body))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)

	//Check that status code is 400
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Test that incorrect UserID fails
	requestBody = addSubscriptionRequest{
		ServiceName: "text",
		Price:       100,
		UserID:      "fake uuid",
		StartDate:   civil.Date{2020, time.April, 1},
	}
	body, err = json.Marshal(requestBody)
	require.NoError(t, err)
	req, err = http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions", server.URL), bytes.NewReader(body))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)

	//Check that status code is 400
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

}

func TestGetSubscription(t *testing.T) {
	server := initServer(t)

	//Make a GET request with incorrect id parameter to make sure it doesn't work
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions/%v", server.URL, 12), http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)

	//Check that status code is 400
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))

	//Close response body
	require.NoError(t, resp.Body.Close())

	//Make a correct GET request
	idForCorrectRequest := uuid.New().String()
	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions/%v", server.URL, idForCorrectRequest), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)

	//Check that status code is 200
	require.Equal(t, http.StatusOK, resp.StatusCode, fmt.Sprintf("expected 200 but got %d", resp.StatusCode))
	defer func() {
		assert.NoError(t, resp.Body.Close())
	}()

	//Decode json response into response struct
	var response getSubscriptionResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&response))

	//Check that the response is correct
	subscription := getSubscriptionResponse{
		ID:          idForCorrectRequest,
		ServiceName: "test",
		Price:       100,
		UserID:      "4efdf076-e7c3-4d2c-bdaf-290c552e3a7e",
		StartDate:   civil.Date{2020, time.April, 1},
		EndDate:     &civil.Date{2025, time.April, 1},
	}

	require.EqualValues(t, subscription, response)

	//Close response body
	require.NoError(t, resp.Body.Close())
}

func TestUpdateSubscription(t *testing.T) {
	server := initServer(t)

	//Make a POST request to make sure it doesn't work
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions/%v", server.URL, uuid.New().String()), http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode, fmt.Sprintf("expected 405 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a correct PATCH request
	serviceName := "test"
	price := int64(100)
	userID := uuid.New().String()
	startDate := civil.Date{2020, time.April, 1}
	endDate := civil.Date{2025, time.April, 1}
	updateRequest := updateSubscriptionRequest{
		ServiceName: &serviceName,
		Price:       &price,
		UserID:      &userID,
		StartDate:   &startDate,
		EndDate:     &endDate,
	}
	requestBody, err := json.Marshal(updateRequest)
	require.NoError(t, err)
	req, err = http.NewRequest(
		http.MethodPatch,
		fmt.Sprintf("%s/subscriptions/%v", server.URL, uuid.New().String()),
		bytes.NewReader(requestBody))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode, fmt.Sprintf("expected 204 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with an incorrectly set id: 34
	req, err = http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/subscriptions/%v", server.URL, 34), bytes.NewReader(requestBody))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with an incorrect UserID to make sure it doesn't work
	*updateRequest.UserID = "incorrect uuid"
	requestBody, err = json.Marshal(updateRequest)
	require.NoError(t, err)
	req, err = http.NewRequest(http.MethodPatch,
		fmt.Sprintf("%s/subscriptions/%v", server.URL, uuid.New().String()),
		bytes.NewReader(requestBody))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with all nil fields to make sure it doesn't work
	updateRequest = updateSubscriptionRequest{}
	requestBody, err = json.Marshal(updateRequest)
	require.NoError(t, err)
	req, err = http.NewRequest(http.MethodPatch,
		fmt.Sprintf("%s/subscriptions/%v", server.URL, uuid.New().String()),
		bytes.NewReader(requestBody))
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())
}

func TestDeleteSubscription(t *testing.T) {
	server := initServer(t)

	//Make a correct DELETE request
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/subscriptions/%v", server.URL, uuid.New().String()), http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode, fmt.Sprintf("expected 204 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a  request without id path value to make sure it doesn't work
	req, err = http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/subscriptions", server.URL), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode, fmt.Sprintf("expected 405 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with id set to 0 to make sure it doesn't work
	req, err = http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/subscriptions/%d", server.URL, 0), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())
}

func TestTotalCost(t *testing.T) {
	server := initServer(t)

	//Make a correct request
	StartDate := civil.Date{2020, time.April, 1}
	EndDate := civil.Date{2025, time.April, 1}
	params := url.Values{}
	params.Add("service_name", "test_service")
	params.Add("user_id", uuid.New().String())
	params.Add("from", StartDate.String())
	params.Add("to", EndDate.String())

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/total_cost?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, fmt.Sprintf("expected 200 but got %d", resp.StatusCode))
	var total totalCostResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&total))
	require.EqualValues(t, total, totalCostResponse{100})
	require.NoError(t, resp.Body.Close())

	//Make a request with incorrect UserID to make sure it doesn't work
	params.Del("user_id")
	params.Add("user_id", "incorrect uuid")

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/total_cost?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())
	params.Del("user_id")
	params.Add("user_id", uuid.New().String())

	//Make a request with From field smaller than minDate to make sure it doesn't work
	StartDate = minDate.AddMonths(-10)
	EndDate = civil.Date{2020, time.April, 1}
	params.Del("from")
	params.Del("to")
	params.Add("from", StartDate.String())
	params.Add("to", EndDate.String())

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/total_cost?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with From field larger than To field to make sure it doesn't work
	StartDate = EndDate.AddMonths(10)
	EndDate = civil.Date{2020, time.April, 1}
	params.Del("from")
	params.Del("to")
	params.Add("from", StartDate.String())
	params.Add("to", EndDate.String())

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/total_cost?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())
}

func TestListSubscriptions(t *testing.T) {
	server := initServer(t)

	// Make a correct request
	StartDate := civil.Date{2020, time.April, 1}
	EndDate := civil.Date{2025, time.April, 1}

	params := url.Values{}
	params.Add("service_name", "test_service")
	params.Add("price", "100")
	params.Add("user_id", uuid.New().String())
	params.Add("start_date", StartDate.String())
	params.Add("end_date", EndDate.String())

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, fmt.Sprintf("expected 200 but got %d", resp.StatusCode))

	//Decode json response into subcriptions array struct
	var response []*listSubscriptionsResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&response))

	subscription := listSubscriptionsResponse{
		ID:          uuid.Nil.String(),
		ServiceName: "test_service",
		Price:       100,
		UserID:      uuid.Nil.String(),
		StartDate:   civil.Date{2020, time.April, 1},
		EndDate:     &civil.Date{2025, time.April, 1},
	}
	require.Equal(t, subscription, *response[0])
	require.NoError(t, resp.Body.Close())

	//Make POST request to make sure it doesn't work
	req, err = http.NewRequest(http.MethodPost, fmt.Sprintf("%s/subscriptions?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with wrong price to make sure it doesn't work
	params = url.Values{}
	params.Add("service_name", "test_service")
	params.Add("price", "100")
	params.Add("user_id", "wrong_uuid")
	params.Add("start_date", StartDate.String())
	params.Add("end_date", EndDate.String())

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with a wrong user_id string
	params = url.Values{}
	params.Add("service_name", "test_service")
	params.Add("price", "wrong")
	params.Add("user_id", uuid.New().String())
	params.Add("start_date", StartDate.String())
	params.Add("end_date", EndDate.String())

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with a wrong start_date to make sure it doesn't work
	params = url.Values{}
	params.Add("service_name", "test_service")
	params.Add("price", "100")
	params.Add("user_id", uuid.New().String())
	params.Add("start_date", "wrong_date")
	params.Add("end_date", EndDate.String())

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

	//Make a request with a wrong end_date to make sure it doesn't work
	params = url.Values{}
	params.Add("service_name", "test_service")
	params.Add("price", "100")
	params.Add("user_id", uuid.New().String())
	params.Add("start_date", StartDate.String())
	params.Add("end_date", "wrong date")

	req, err = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/subscriptions?%s", server.URL, params.Encode()), http.NoBody)
	require.NoError(t, err)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, fmt.Sprintf("expected 400 but got %d", resp.StatusCode))
	require.NoError(t, resp.Body.Close())

}
