package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/civil"
	"github.com/dafraer/effective-mobile-task/ids"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// initStore initializes store for tests
func initStore() (Storer, error) {
	//Load environment variables
	err := godotenv.Load("../.env")
	if err != nil {
		panic(err)
	}
	dbConnStr := os.Getenv("DB_URI")
	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		return nil, err
	}

	//Perform migrations
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, err
	}
	m, err := migrate.NewWithDatabaseInstance("file://../db/migrations", "postgres", driver)
	if err != nil {
		return nil, err
	}
	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		panic(err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		panic(err)
	}

	//Create logger
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(fmt.Errorf("error while creating new Logger, %v ", err))
	}
	sugar := logger.Sugar()

	//Returns the new storage
	return New(db, sugar), nil
}

func TestAddSubscription(t *testing.T) {
	//Initialize the store
	store, err := initStore()
	assert.NoError(t, err)

	//Save the subscription
	endDate := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))
	subscription := Subscription{
		ID:          ids.SubscriptionID{uuid.New()},
		ServiceName: "Yandex Plus",
		Price:       500,
		UserID:      ids.UserID{uuid.New()},
		StartDate:   civil.DateOf(time.Now()),
		EndDate:     &endDate,
	}
	id, err := store.AddSubscription(context.Background(), &subscription)
	assert.NoError(t, err)

	//Check that id is not empty
	assert.NotEmpty(t, id)
}

func TestGetSubscription(t *testing.T) {
	//Initialize the store
	store, err := initStore()
	assert.NoError(t, err)

	//Save the subscription
	endDate := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))
	subscription := Subscription{
		ID:          ids.SubscriptionID{uuid.New()},
		ServiceName: "Yandex Plus",
		Price:       500,
		UserID:      ids.UserID{uuid.New()},
		StartDate:   civil.DateOf(time.Now()),
		EndDate:     &endDate,
	}
	id, err := store.AddSubscription(context.Background(), &subscription)
	assert.NoError(t, err)

	//Check that id is not empty
	assert.NotEmpty(t, id)

	recievedSubscription, err := store.GetSubscription(context.Background(), id)
	assert.NoError(t, err)

	assert.Equal(t, subscription, *recievedSubscription)
}

func TestDeleteSubscription(t *testing.T) {
	//Initialize the store
	store, err := initStore()
	assert.NoError(t, err)

	//Save the subscription
	endDate := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))
	subscription := Subscription{
		ID:          ids.SubscriptionID{uuid.New()},
		ServiceName: "Yandex Plus",
		Price:       500,
		UserID:      ids.UserID{uuid.New()},
		StartDate:   civil.DateOf(time.Now()),
		EndDate:     &endDate,
	}
	id, err := store.AddSubscription(context.Background(), &subscription)
	assert.NoError(t, err)

	//Check that id is not empty
	assert.NotEmpty(t, id)

	assert.NoError(t, store.DeleteSubscription(context.Background(), id))

	recievedSubscription, err := store.GetSubscription(context.Background(), id)
	assert.ErrorIs(t, err, sql.ErrNoRows)

	assert.Nil(t, recievedSubscription)
}

func TestUpdateSubscription(t *testing.T) {
	//Initialize the store
	store, err := initStore()
	assert.NoError(t, err)

	//Save the subscription
	endDate := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))
	subscription := Subscription{
		ID:          ids.SubscriptionID{uuid.New()},
		ServiceName: "Yandex Plus",
		Price:       500,
		UserID:      ids.UserID{uuid.New()},
		StartDate:   civil.DateOf(time.Now()),
		EndDate:     &endDate,
	}
	id, err := store.AddSubscription(context.Background(), &subscription)
	assert.NoError(t, err)

	//Check that id is not empty
	assert.NotEmpty(t, id)
	subscription.Price = 899
	params := UpdateSubscriptionParams{
		ID:          &subscription.ID,
		ServiceName: &subscription.ServiceName,
		Price:       &subscription.Price,
		UserID:      &subscription.UserID,
		StartDate:   &subscription.StartDate,
		EndDate:     subscription.EndDate,
	}
	assert.NoError(t, store.UpdateSubscription(context.Background(), &params))

	recievedSubscription, err := store.GetSubscription(context.Background(), id)
	assert.NoError(t, err)
	assert.Equal(t, subscription, *recievedSubscription)

}

func TestListSubscriptions(t *testing.T) {
	//Initialize the store
	store, err := initStore()
	assert.NoError(t, err)

	//Save a lot of subscriptions
	yandexPlusUser := ids.UserID{uuid.New()}
	yandexPlusStart := civil.DateOf(time.Now())
	yandexPlusEnd := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))

	yandexMusicUser := ids.UserID{uuid.New()}
	yandexMusicStart := civil.DateOf(time.Now())
	yandexMusicEnd := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))

	primeUser := ids.UserID{uuid.New()}
	primeStart := civil.Date{Year: 2024, Month: 1, Day: 1}
	primeEnd := civil.Date{Year: 2024, Month: 2, Day: 1}

	spotifyUser := ids.UserID{uuid.New()}
	spotifyStart := civil.Date{Year: 2024, Month: 3, Day: 1}
	spotifyEnd := civil.Date{Year: 2024, Month: 4, Day: 1}

	appleUser := ids.UserID{uuid.New()}
	appleStart := civil.Date{Year: 2023, Month: 12, Day: 15}
	appleEnd := civil.Date{Year: 2024, Month: 1, Day: 15}

	hboUser := ids.UserID{uuid.New()}
	hboStart := civil.Date{Year: 2025, Month: 1, Day: 10}
	hboEnd := civil.Date{Year: 2025, Month: 2, Day: 10}

	copilotUser := ids.UserID{uuid.New()}
	copilotStart := civil.Date{Year: 2024, Month: 6, Day: 6}
	copilotEnd := civil.Date{Year: 2024, Month: 7, Day: 6}

	disneyUser := ids.UserID{uuid.New()}
	disneyStart := civil.Date{Year: 2024, Month: 7, Day: 7}
	disneyEnd := civil.Date{Year: 2024, Month: 8, Day: 7}

	notionUser := ids.UserID{uuid.New()}
	notionStart := civil.Date{Year: 2024, Month: 5, Day: 5}
	notionEnd := civil.Date{Year: 2024, Month: 6, Day: 5}

	courseraUser := ids.UserID{uuid.New()}
	courseraStart := civil.Date{Year: 2024, Month: 8, Day: 8}
	courseraEnd := civil.Date{Year: 2024, Month: 9, Day: 8}

	subscriptions := []Subscription{
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Yandex Plus",
			Price:       500,
			UserID:      yandexPlusUser,
			StartDate:   yandexPlusStart,
			EndDate:     &yandexPlusEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Yandex Music",
			Price:       299,
			UserID:      yandexMusicUser,
			StartDate:   yandexMusicStart,
			EndDate:     &yandexMusicEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Prime Video",
			Price:       1299,
			UserID:      primeUser,
			StartDate:   primeStart,
			EndDate:     &primeEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Spotify",
			Price:       999,
			UserID:      spotifyUser,
			StartDate:   spotifyStart,
			EndDate:     &spotifyEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Apple TV+",
			Price:       699,
			UserID:      appleUser,
			StartDate:   appleStart,
			EndDate:     &appleEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "HBO Max",
			Price:       1499,
			UserID:      hboUser,
			StartDate:   hboStart,
			EndDate:     &hboEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "GitHub Copilot",
			Price:       1000,
			UserID:      copilotUser,
			StartDate:   copilotStart,
			EndDate:     &copilotEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Disney+",
			Price:       799,
			UserID:      disneyUser,
			StartDate:   disneyStart,
			EndDate:     &disneyEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Notion",
			Price:       250,
			UserID:      notionUser,
			StartDate:   notionStart,
			EndDate:     &notionEnd,
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Coursera Plus",
			Price:       3500,
			UserID:      courseraUser,
			StartDate:   courseraStart,
			EndDate:     &courseraEnd,
		},
	}

	for _, v := range subscriptions {
		id, err := store.AddSubscription(context.Background(), &v)
		assert.NoError(t, err)
		assert.NotEmpty(t, id)
	}

	//Create a bunch of filter params
	serviceName := "Yandex Plus"
	price := int64(400)
	usrID := ids.UserID{UUID: uuid.New()}
	startDate := civil.DateOf(time.Now())
	endDate := civil.DateOf(time.Now().Add(time.Hour * 24 * 30))
	params := ListSubscriptionsParams{ServiceName: &serviceName, Price: &price, UserID: &usrID, StartDate: &startDate, EndDate: &endDate}

	paramsArray := make([]ListSubscriptionsParams, 0, 10)
	paramsArray = append(paramsArray, params)
	yandexMusicService := "Yandex Music"
	yandexMusicPrice := int64(299)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &yandexMusicService,
			Price:       &yandexMusicPrice,
			UserID:      &yandexMusicUser,
			StartDate:   &yandexMusicStart,
			EndDate:     &yandexMusicEnd})

	primeService := "Prime Video"
	primePrice := int64(1299)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &primeService,
			Price:       &primePrice,
			UserID:      &primeUser,
			StartDate:   &primeStart,
			EndDate:     &primeEnd})

	spotifyService := "Spotify"
	spotifyPrice := int64(999)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &spotifyService,
			Price:       &spotifyPrice,
			UserID:      &spotifyUser,
			StartDate:   &spotifyStart,
			EndDate:     &spotifyEnd})

	appleService := "Apple TV+"
	applePrice := int64(699)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &appleService,
			Price:       &applePrice,
			UserID:      &appleUser,
			StartDate:   &appleStart,
			EndDate:     &appleEnd})

	hboService := "HBO Max"
	hboPrice := int64(1499)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &hboService,
			Price:       &hboPrice,
			UserID:      &hboUser,
			StartDate:   &hboStart,
			EndDate:     &hboEnd})

	copilotService := "GitHub Copilot"
	copilotPrice := int64(1000)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &copilotService,
			Price:       &copilotPrice,
			UserID:      &copilotUser,
			StartDate:   &copilotStart,
			EndDate:     &copilotEnd})

	disneyService := "Disney+"
	disneyPrice := int64(799)
	paramsArray = append(paramsArray,
		ListSubscriptionsParams{
			ServiceName: &disneyService,
			Price:       &disneyPrice,
			UserID:      &disneyUser,
			StartDate:   &disneyStart,
			EndDate:     &disneyEnd})

	unmatchedPrice := int64(123456)
	paramsArray = append(paramsArray, ListSubscriptionsParams{Price: &unmatchedPrice})

	futureStart := civil.Date{Year: 2099, Month: 1, Day: 1}
	paramsArray = append(paramsArray, ListSubscriptionsParams{StartDate: &futureStart})

	randomUser := ids.UserID{uuid.New()}
	paramsArray = append(paramsArray, ListSubscriptionsParams{UserID: &randomUser})

	for _, params := range paramsArray {
		records, err := store.ListSubscriptions(context.Background(), &params)
		assert.NoError(t, err)
		for _, record := range records {
			assert.Equal(t, *params.ServiceName, record.ServiceName)
			assert.Equal(t, *params.Price, record.Price)
			assert.Equal(t, *params.UserID, record.UserID)
			assert.Equal(t, *params.StartDate, record.StartDate)
			assert.Equal(t, *params.EndDate, *record.EndDate)
		}
	}
}

type testCase struct {
	filter   TotalCostFilter
	expected int64
}

func TestTotalCost(t *testing.T) {
	//Initialize the store
	store, err := initStore()
	assert.NoError(t, err)

	//Save subscriptions
	userA := ids.UserID{uuid.New()}
	userB := ids.UserID{uuid.New()}
	userC := ids.UserID{uuid.New()}
	subscriptions := []Subscription{
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Netflix",
			Price:       1000,
			UserID:      userA,
			StartDate:   civil.Date{Year: 2024, Month: 1, Day: 1},
			EndDate:     &civil.Date{Year: 2024, Month: 2, Day: 1},
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Netflix",
			Price:       1200,
			UserID:      userB,
			StartDate:   civil.Date{Year: 2024, Month: 2, Day: 1},
			EndDate:     &civil.Date{Year: 2024, Month: 3, Day: 1},
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Spotify",
			Price:       500,
			UserID:      userA,
			StartDate:   civil.Date{Year: 2024, Month: 3, Day: 5},
			EndDate:     &civil.Date{Year: 2024, Month: 4, Day: 5},
		},
		{
			ID:          ids.SubscriptionID{uuid.New()},
			ServiceName: "Disney+",
			Price:       800,
			UserID:      userC,
			StartDate:   civil.Date{Year: 2024, Month: 5, Day: 1},
			EndDate:     &civil.Date{Year: 2024, Month: 6, Day: 1},
		},
	}

	for _, s := range subscriptions {
		id, err := store.AddSubscription(context.Background(), &s)
		assert.NoError(t, err)
		assert.NotEmpty(t, id)
	}

	//Create filters and expected totals
	netflix := "Netflix"
	spotify := "Spotify"
	testCases := []testCase{
		{
			filter: TotalCostFilter{
				From: civil.Date{Year: 2023, Month: 12, Day: 31},
				To:   civil.Date{Year: 2024, Month: 12, Day: 31}},
			expected: 3500,
		},
		{
			filter: TotalCostFilter{
				From: civil.Date{Year: 2024, Month: 1, Day: 1},
				To:   civil.Date{Year: 2024, Month: 12, Day: 31}, UserID: &userA},
			expected: 1500,
		},
		{
			filter: TotalCostFilter{
				From: civil.Date{Year: 2024, Month: 1, Day: 1},
				To:   civil.Date{Year: 2024, Month: 12, Day: 31}, ServiceName: &netflix},
			expected: 2200,
		},
		{
			filter: TotalCostFilter{
				From: civil.Date{Year: 2024, Month: 3, Day: 1},
				To:   civil.Date{Year: 2024, Month: 4, Day: 30}, ServiceName: &spotify},
			expected: 500,
		},
	}

	for _, tc := range testCases {
		total, err := store.TotalCost(context.Background(), &tc.filter)
		assert.NoError(t, err)
		assert.Equal(t, tc.expected, total)
	}
}
