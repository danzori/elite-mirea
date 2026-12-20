package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/danzori/elite-mirea/internal/httpapi"
	"github.com/danzori/elite-mirea/internal/postgresrepo"
	"github.com/danzori/elite-mirea/internal/task"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	dsn := os.Getenv("TASKS_DSN")
	if dsn == "" {
		return errors.New("set TASKS_DSN")
	}

	db, err := openDB(dsn)
	if err != nil {
		return errors.New("database connection failed; check TASKS_DSN and PostgreSQL")
	}

	pool, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection pool: %w", err)
	}

	defer pool.Close()

	repo := postgresrepo.New(db)
	service := task.New(repo)
	router := httpapi.New(service)

	srv := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Println("HTTP server listening on http://127.0.0.1:8080")

	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("start HTTP: %w", err)
	}

	return nil
}

func openDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(
		postgres.Open(dsn), &gorm.Config{
			TranslateError: true,
			Logger:         logger.Default.LogMode(logger.Silent),
		},
	)
	if err != nil {
		return nil, err
	}

	pool, err := db.DB()
	if err != nil {
		return nil, err
	}

	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(5)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = pool.PingContext(ctx); err != nil {
		_ = pool.Close()

		return nil, err
	}

	return db, nil
}
