package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dafraer/effective-mobile-task/api"
	_ "github.com/dafraer/effective-mobile-task/docs"
	"github.com/dafraer/effective-mobile-task/store"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// --- General API Information ---
// @title           Effective Mobile Task API
// @version         1.0
// @description     Technical task for the position of Junior Golang Developer at Effective Mobile
// @host            localhost:8000
// @BasePath        /
// @schemes         http
const (
	logLevelDebug = "debug"
	logLevelInfo  = "info"
	logLevelWarn  = "warn"
	logLevelError = "error"
)

func main() {
	//Load environment variables
	godotenv.Load()
	port := os.Getenv("PORT")
	dbConnStr := os.Getenv("DB_URI")
	logLevel := os.Getenv("LOG_LEVEL")
	if port == "" {
		panic("error port not found in .env")
	}
	if dbConnStr == "" {
		panic("error db_uri not found in .env")
	}
	if logLevel == "" {
		logLevel = logLevelInfo
	}

	//Create logger
	loggerCfg := zap.NewDevelopmentConfig()
	switch logLevel {
	case logLevelDebug:
		loggerCfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case logLevelInfo:
		loggerCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case logLevelWarn:
		loggerCfg.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case logLevelError:
		loggerCfg.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		loggerCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	logger, err := loggerCfg.Build()
	if err != nil {
		panic(fmt.Errorf("error while creating new Logger, %v ", err))
	}
	sugar := logger.Sugar()
	defer func() {
		if err := sugar.Sync(); err != nil {
			panic(err)
		}
	}()

	sugar.Infow("Loaded environment variables")

	//Connect to the db and perform migrations
	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		panic(err)
	}
	sugar.Infow("Connection to the database established")

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		panic(err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://db/migrations", "postgres", driver)
	if err != nil {
		panic(err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		panic(err)
	}
	storage := store.New(db, sugar)
	sugar.Infow("Migrations performed")

	//Create and run the service
	service := api.New(sugar, storage)
	sugar.Infow("New service created")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	if err := service.Run(ctx, port); err != nil {
		panic(err)
	}
	sugar.Infow("Service stopped")
}
