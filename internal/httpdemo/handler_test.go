package httpdemo_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/danzori/elite-mirea/internal/httpdemo"
)

func TestHealth(t *testing.T) {
	handler := httpdemo.NewHandler(httpdemo.NewStore())
	resp := request(t, handler, http.MethodGet, "/health", "", "")

	if resp.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.Code, http.StatusOK)
	}

	if got := resp.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %s, want application/json", got)
	}

	if got := strings.TrimSpace(resp.Body.String()); got != `{"status":"ok"}` {
		t.Errorf("body = %q, want %s", got, `{"status":"ok"}`)
	}
}

func TestListTasksEmpty(t *testing.T) {
	handler := httpdemo.NewHandler(httpdemo.NewStore())
	resp := request(t, handler, http.MethodGet, "/tasks", "", "")

	if resp.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.Code, http.StatusOK)
	}

	if got := strings.TrimSpace(resp.Body.String()); got != "[]" {
		t.Errorf("body = %q, want []", got)
	}
}

func TestCreateAndList(t *testing.T) {
	handler := httpdemo.NewHandler(httpdemo.NewStore())
	created := request(
		t, handler, http.MethodPost, "/tasks",
		`{"title":"Изучить HTTP","priority":2}`, "application/json",
	)

	if created.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", created.Code, http.StatusCreated)
	}

	want := httpdemo.Task{
		ID:       1,
		Title:    "Изучить HTTP",
		Status:   "new",
		Priority: 2,
	}

	var task httpdemo.Task
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatalf("decode created task: %v", err)
	}

	if task != want {
		t.Errorf("created task = %+v, want %+v", task, want)
	}

	listed := request(t, handler, http.MethodGet, "/tasks", "", "")

	if listed.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", listed.Code, http.StatusOK)
	}

	var tasks []httpdemo.Task
	if err := json.Unmarshal(listed.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("decode task list: %v", err)
	}

	if !slices.Equal(tasks, []httpdemo.Task{want}) {
		t.Errorf("tasks = %+v, want [%+v]", tasks, want)
	}
}

func TestCreateTaskErrors(t *testing.T) {
	largeBody := `{"title":"` + strings.Repeat("X", 1<<20) + `","priority":2}`

	tests := []struct {
		name        string
		body        string
		contentType string
		wantStatus  int
	}{
		{
			name:       "missing content type",
			body:       `{}`,
			wantStatus: http.StatusUnsupportedMediaType,
		},
		{
			name:        "wrong content type",
			body:        `{}`,
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
		},
		{
			name:        "invalid JSON",
			body:        `{oops`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "unknown field",
			body:        `{"title":"A","priority":2,"extra":1}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "multiple JSON values",
			body:        `{"title":"A","priority":2}{"title":"B","priority":2}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "blank title",
			body:        `{"title":"  ","priority":2}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "invalid priority",
			body:        `{"title":"A","priority":4}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "missing priority",
			body:        `{"title":"A"}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "body too large",
			body:        largeBody,
			contentType: "application/json",
			wantStatus:  http.StatusRequestEntityTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				store := httpdemo.NewStore()
				resp := request(t, httpdemo.NewHandler(store), http.MethodPost, "/tasks", tt.body, tt.contentType)

				if resp.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d, body = %q", resp.Code, tt.wantStatus, resp.Body.String())
				}

				if got := len(store.List()); got != 0 {
					t.Errorf("task count = %d, want 0", got)
				}
			},
		)
	}
}

func TestRouting(t *testing.T) {
	handler := httpdemo.NewHandler(httpdemo.NewStore())
	if resp := request(t, handler, "PUT", "/tasks", "", ""); resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT /tasks: status = %d, want %d", resp.Code, http.StatusMethodNotAllowed)
	}

	if resp := request(t, handler, "GET", "/missing", "", ""); resp.Code != http.StatusNotFound {
		t.Fatalf("GET /missing: status = %d, want %d", resp.Code, http.StatusNotFound)
	}
}

func TestConcurrentStore(t *testing.T) {
	store := httpdemo.NewStore()

	const count = 100

	var wg sync.WaitGroup

	for i := range count {
		wg.Go(
			func() {
				if _, err := store.Add(fmt.Sprintf("Задача %d", i), 2); err != nil {
					t.Errorf("Add: %v", err)
				}

				_ = store.List()
			},
		)
	}

	wg.Wait()

	tasks := store.List()
	if len(tasks) != count {
		t.Errorf("task count = %d, want %d", len(tasks), count)
	}

	seen := make(map[int64]struct{}, len(tasks))

	for _, task := range tasks {
		if _, exists := seen[task.ID]; exists {
			t.Fatalf("duplicate task ID %d", task.ID)
		}

		seen[task.ID] = struct{}{}
	}
}

func request(t *testing.T, handler http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	out := httptest.NewRecorder()
	handler.ServeHTTP(out, req)

	return out
}
