package main

import (
	"encoding/json/v2"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const (
	tasksPath = "/api/v1/tasks"
	jsonMedia = "application/json"
)

func TestTaskAPI(t *testing.T) {
	router := newRouter(newStore())

	request(t, router, http.MethodGet, "/health", "", "", http.StatusOK)

	empty := request(t, router, http.MethodGet, tasksPath, "", "", http.StatusOK)
	if got := strings.TrimSpace(empty.Body.String()); got != "[]" {
		t.Errorf("empty list = %q, want = []", got)
	}

	created := request(
		t, router, http.MethodPost, tasksPath,
		`{"title":"  Learn Gin  ","priority":2}`, jsonMedia, http.StatusCreated,
	)

	want := Task{
		ID:       1,
		Title:    "Learn Gin",
		Status:   "new",
		Priority: 2,
	}

	var task Task
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatalf("decode created task: %v", err)
	}

	if task != want {
		t.Errorf("created task = %+v, want %+v", task, want)
	}

	found := request(t, router, http.MethodGet, tasksPath+"/1", "", "", http.StatusOK)

	var got Task
	if err := json.Unmarshal(found.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode task by ID: %v", err)
	}

	if got != want {
		t.Errorf("task by ID = %+v, want %+v", got, want)
	}

	filtered := request(t, router, http.MethodGet, tasksPath+"?status=new", "", "", http.StatusOK)
	if tasks := decodeTaskList(t, filtered.Body.Bytes()); !slices.Equal(tasks, []Task{want}) {
		t.Errorf("new tasks = %+v, want [%+v]", tasks, want)
	}

	done := request(t, router, http.MethodGet, tasksPath+"?status=done", "", "", http.StatusOK)
	if got := strings.TrimSpace(done.Body.String()); got != "[]" {
		t.Errorf("done tasks = %q, want = []", got)
	}
}

func TestRoutingAndQueryErrors(t *testing.T) {
	router := newRouter(newStore())

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{
			name:       "zero ID",
			method:     http.MethodGet,
			path:       tasksPath + "/0",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid ID",
			method:     http.MethodGet,
			path:       tasksPath + "/abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing task",
			method:     http.MethodGet,
			path:       tasksPath + "/99",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid status",
			method:     http.MethodGet,
			path:       tasksPath + "?status=bad",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unsupported method",
			method:     http.MethodPut,
			path:       tasksPath,
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "unknown route",
			method:     http.MethodGet,
			path:       "/unknown",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				request(t, router, tt.method, tt.path, "", "", tt.wantStatus)
			},
		)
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
				store := newStore()
				want := store.add("Existing task", 2)
				router := newRouter(store)

				request(t, router, http.MethodPost, tasksPath, tt.body, tt.contentType, tt.wantStatus)

				resp := request(t, router, http.MethodGet, tasksPath, "", "", http.StatusOK)
				if tasks := decodeTaskList(t, resp.Body.Bytes()); !slices.Equal(tasks, []Task{want}) {
					t.Errorf("tasks = %+v, want [%+v]", tasks, want)
				}
			},
		)
	}
}

func decodeTaskList(t *testing.T, body []byte) []Task {
	t.Helper()

	var tasks []Task
	if err := json.Unmarshal(body, &tasks); err != nil {
		t.Fatalf("decode task list: %v", err)
	}

	return tasks
}
