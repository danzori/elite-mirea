package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestHealth(t *testing.T) {
	router := newRouter(nil)

	request(t, router, http.MethodGet, "/health", "", "", http.StatusOK)
	request(t, router, http.MethodGet, "/unknown", "", "", http.StatusNotFound)
	request(t, router, "PATCH", "/api/v1/tasks/1", "", "", http.StatusMethodNotAllowed)
	request(t, router, http.MethodGet, "/api/v1/tasks/0", "", "", http.StatusBadRequest)
}

func TestCRUDPostgres(t *testing.T) {
	tx, project := setupTestDB(t)
	router := newRouter(tx)

	const (
		tasksPath   = "/api/v1/tasks"
		contentType = "application/json"
	)

	request(t, router, http.MethodGet, "/api/v1/projects", "", "", http.StatusOK)

	projectPath := fmt.Sprintf("%s?project_id=%d", tasksPath, project.ID)

	empty := request(t, router, http.MethodGet, projectPath, "", "", http.StatusOK)
	if got := empty.Body.String(); got != "[]" {
		t.Errorf("empty list = %q, want []", got)
	}

	body := fmt.Sprintf(`{"project_id":%d,"title":"  API task  ","priority":2}`, project.ID)
	resp := request(t, router, http.MethodPost, tasksPath, body, contentType, http.StatusCreated)
	created := decodeTask(t, resp.Body.Bytes())

	if created.ID <= 0 {
		t.Fatalf("created task ID = %d, want a positive ID", created.ID)
	}

	if created.ProjectID != project.ID || created.Project.ID != project.ID {
		t.Errorf("project_id = %d, project.id = %d, want = %d", created.ProjectID, created.Project.ID, project.ID)
	}

	if created.Title != "API task" || created.Status != "new" || created.Priority != 2 {
		t.Errorf(
			"created task = %+v, want title %q, status %q, priority %d",
			created, "API task", "new", 2,
		)
	}

	taskPath := fmt.Sprintf("%s/%d", tasksPath, created.ID)
	resp = request(t, router, http.MethodGet, taskPath, "", "", http.StatusOK)
	found := decodeTask(t, resp.Body.Bytes())

	if found.ID != created.ID || found.Project.ID != project.ID {
		t.Errorf(
			"GET returned task ID %d and project ID %d, want %d and %d",
			found.ID, found.Project.ID, created.ID, project.ID,
		)
	}

	newProjectTasksPath := projectPath + "&status=new"
	resp = request(t, router, http.MethodGet, newProjectTasksPath, "", "", http.StatusOK)
	tasks := decodeTaskList(t, resp.Body.Bytes())

	if len(tasks) != 1 || tasks[0].ID != created.ID {
		t.Errorf("filtered tasks = %+v, want only task %d", tasks, created.ID)
	}

	request(t, router, http.MethodGet, tasksPath+"?project_id=0", "", "", http.StatusBadRequest)
	request(t, router, http.MethodGet, tasksPath+"?status=bad", "", "", http.StatusBadRequest)
	request(
		t, router, http.MethodPost, tasksPath,
		`{"project_id":9223372036854775807,"title":"x","priority":1}`,
		contentType, http.StatusNotFound,
	)
	request(t, router, http.MethodPost, tasksPath, `{}`, contentType, http.StatusBadRequest)
	request(t, router, http.MethodPut, taskPath, `{"title":"x","status":"bad","priority":2}`, contentType, http.StatusBadRequest)

	resp = request(t, router, http.MethodPut, taskPath, `{"title":"Updated","status":"done","priority":3}`, contentType, http.StatusOK)
	updated := decodeTask(t, resp.Body.Bytes())

	if updated.ID != created.ID || updated.ProjectID != project.ID {
		t.Errorf(
			"updated task ID = %d, project ID = %d, want %d and %d",
			updated.ID, updated.ProjectID, created.ID, project.ID,
		)
	}

	if updated.Title != "Updated" || updated.Status != "done" || updated.Priority != 3 {
		t.Errorf(
			"updated task = %+v, want title %q, status %q, priority %d",
			updated, "Updated", "done", 3,
		)
	}

	var saved Task
	if err := tx.First(&saved, created.ID).Error; err != nil {
		t.Fatalf("read updated task from database: %v", err)
	}

	if saved.Title != updated.Title || saved.Status != updated.Status || saved.Priority != updated.Priority {
		t.Errorf("saved task = %+v, want fields from %+v", saved, updated)
	}

	resp = request(t, router, http.MethodGet, newProjectTasksPath, "", "", http.StatusOK)
	if got := resp.Body.String(); got != "[]" {
		t.Errorf("new task after update = %q, want []", got)
	}

	deleted := request(t, router, http.MethodDelete, taskPath, "", "", http.StatusNoContent)
	if deleted.Body.Len() != 0 {
		t.Errorf("DELETE body = %q, want empty body", deleted.Body.String())
	}

	request(t, router, http.MethodGet, taskPath, "", "", http.StatusNotFound)
	request(t, router, http.MethodPut, taskPath, `{"title":"x","status":"done","priority":1}`, contentType, http.StatusNotFound)
	request(t, router, http.MethodDelete, taskPath, "", "", http.StatusNotFound)
}

func setupTestDB(t *testing.T) (*gorm.DB, Project) {
	t.Helper()

	dsn := os.Getenv("TASKS_TEST_DSN")
	if dsn == "" {
		t.Skip("set TASKS_TEST_DSN")
	}

	db, err := openDB(dsn)
	if err != nil {
		t.Fatal("test database connection failed")
	}

	pool, err := db.DB()
	if err != nil {
		t.Fatalf("get test database pool: %v", err)
	}

	t.Cleanup(
		func() {
			if err := pool.Close(); err != nil {
				t.Errorf("close test database pool: %v", err)
			}
		},
	)

	db = db.WithContext(t.Context())

	var databaseName string
	if err := db.Raw("SELECT current_database()").Scan(&databaseName).Error; err != nil {
		t.Fatalf("read test database name: %v", err)
	}

	if databaseName != "tasks_lab_test" {
		t.Fatalf("database = %q, want tasks_lab_test", databaseName)
	}

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin test transaction: %v", tx.Error)
	}

	t.Cleanup(
		func() {
			if err := tx.Rollback().Error; err != nil && !errors.Is(err, sql.ErrTxDone) {
				t.Errorf("rollback test transaction: %v", err)
			}
		},
	)

	project := Project{
		Name: fmt.Sprintf("api-test-%d", time.Now().UnixNano()),
	}

	if err = tx.Create(&project).Error; err != nil {
		t.Fatalf("create test project: %v", err)
	}

	return tx, project
}

func decodeTask(t *testing.T, body []byte) Task {
	t.Helper()

	var task Task
	if err := json.Unmarshal(body, &task); err != nil {
		t.Fatalf("decode task: %v", err)
	}

	return task
}

func decodeTaskList(t *testing.T, body []byte) []Task {
	t.Helper()

	var tasks []Task
	if err := json.Unmarshal(body, &tasks); err != nil {
		t.Fatalf("decode task list: %v", err)
	}

	return tasks
}
