package httpapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danzori/elite-mirea/internal/task"
)

type memoryRepo struct {
	task.Repository

	err   error
	calls int
}

func (r *memoryRepo) Get(_ context.Context, id int64) (task.Task, error) {
	r.calls++

	return task.Task{
		ID:    id,
		Title: "Demo",
	}, r.err
}

func TestGetContract(t *testing.T) {
	internalErr := errors.New("internal error")

	tests := []struct {
		name       string
		id         string
		repoErr    error
		wantStatus int
		wantCalls  int
	}{
		{name: "ok", id: "7", wantStatus: http.StatusOK, wantCalls: 1},
		{name: "bad path", id: "abc", wantStatus: http.StatusBadRequest},
		{name: "not found", id: "7", repoErr: task.ErrNotFound, wantStatus: http.StatusNotFound, wantCalls: 1},
		{name: "conflict", id: "7", repoErr: task.ErrConflict, wantStatus: http.StatusConflict, wantCalls: 1},
		{name: "internal", id: "7", repoErr: internalErr, wantStatus: http.StatusInternalServerError, wantCalls: 1},
		{name: "zero ID", id: "0", wantStatus: http.StatusBadRequest},
		{name: "another missing task", id: "99", repoErr: task.ErrNotFound, wantStatus: http.StatusNotFound, wantCalls: 1},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				repo := &memoryRepo{err: tt.repoErr}
				router := New(task.New(repo))

				req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/tasks/"+tt.id, nil)
				resp := httptest.NewRecorder()
				router.ServeHTTP(resp, req)

				if repo.calls != tt.wantCalls {
					t.Errorf("repository calls = %d, want %d", repo.calls, tt.wantCalls)
				}

				if resp.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d", resp.Code, tt.wantStatus)
				}

				if got := resp.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
					t.Errorf("Content-Type = %q, want application/json", got)
				}

				if tt.wantStatus == http.StatusOK {
					var result task.Task
					if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
						t.Fatalf("decode task: %v", err)
					}

					if result.ID != 7 || result.Title != "Demo" {
						t.Errorf("task = %+v, want ID 7 and title %q", result, "Demo")
					}

					return
				}

				var result map[string]string
				if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
					t.Fatalf("decode error response: %v", err)
				}

				if result["error"] == "" {
					t.Errorf("missing error message in %q", resp.Body.String())
				}

				if tt.wantStatus == http.StatusInternalServerError && result["error"] != "internal server error" {
					t.Errorf("error = %q, want = %q", result["error"], "internal server error")
				}
			},
		)
	}
}
