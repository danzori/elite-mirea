package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestValidation(t *testing.T) {
	tests := []struct {
		name     string
		priority int16
		want     string
		wantErr  error
	}{
		{name: "  Go GORM  ", priority: 2, want: "Go GORM", wantErr: nil},
		{name: "", priority: 2, wantErr: ErrInvalidTask},
		{name: " \t ", priority: 1, wantErr: ErrInvalidTask},
		{name: "Задача", priority: 0, wantErr: ErrInvalidTask},
		{name: "Задача", priority: 4, wantErr: ErrInvalidTask},
	}

	for _, tt := range tests {
		got, err := validateNewTask(tt.name, tt.priority)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("title %q priority %d: err=%v, want %v", tt.name, tt.priority, err, tt.wantErr)
		}

		if got != tt.want {
			t.Fatalf("title %q priority %d: got=%q, want %q", tt.name, tt.priority, got, tt.want)
		}
	}
}

func TestParseID(t *testing.T) {
	id, err := parseID("10")
	if err != nil || id != 10 {
		t.Fatalf("parseID(10): got %d, err=%v", id, err)
	}

	for _, raw := range []string{"", "0", "-1", "abc", "999999999999999999999999"} {
		if _, err := parseID(raw); err == nil {
			t.Fatalf("parseID(%q): expected error", raw)
		}
	}
}

func TestPostgresRepository(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	tx, project := setupTestDB(ctx, t)

	task, err := createTask(ctx, tx, project.ID, "  Учебная  ", 2)
	if err != nil || task.ID == 0 || task.Title != "Учебная" {
		t.Fatalf("create: %+v %v", task, err)
	}

	got, err := getTask(ctx, tx, task.ID)
	if err != nil || got.Project.Name != project.Name {
		t.Fatalf("get: %+v %v", got, err)
	}

	tasks, err := listProjectTasks(ctx, tx, project.ID)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("filter: %+v %v", tasks, err)
	}

	if err := completeTask(ctx, tx, task.ID); err != nil {
		t.Fatal(err)
	}

	got, err = getTask(ctx, tx, task.ID)
	if err != nil || got.Status != "done" {
		t.Fatalf("complete: %+v %v", got, err)
	}

	if err := deleteTask(ctx, tx, task.ID); err != nil {
		t.Fatal(err)
	}

	_, err = getTask(ctx, tx, task.ID)
	if !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("после удаления: %v", err)
	}

	if err := deleteTask(ctx, tx, task.ID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("повторное удаление: %v", err)
	}
}

func setupTestDB(ctx context.Context, t *testing.T) (*gorm.DB, Project) {
	t.Helper()

	dsn := os.Getenv("TASKS_TEST_DSN")
	if dsn == "" {
		t.Skip("требуется TASKS_TEST_DSN")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(
		func() {
			if err := pool.Close(); err != nil {
				t.Errorf("закрытие пула соединений: %v", err)
			}
		},
	)

	if err = pool.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}

	t.Cleanup(
		func() {
			if err := tx.Rollback().Error; err != nil && !errors.Is(err, sql.ErrTxDone) {
				t.Errorf("откат транзакции: %v", err)
			}
		},
	)

	project := Project{
		Name: fmt.Sprintf("test-gorm-%d", time.Now().UnixNano()),
	}

	if err = tx.Create(&project).Error; err != nil {
		t.Fatal(err)
	}

	return tx, project
}
