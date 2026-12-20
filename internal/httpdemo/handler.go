package httpdemo

import (
	"encoding/json/v2"
	"errors"
	"io"
	"mime"
	"net/http"
)

func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /health", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		},
	)

	mux.HandleFunc("GET /tasks", getTasksHandler(store))
	mux.HandleFunc("POST /tasks", createTaskHandler(store))

	return mux
}

func getTasksHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		data, err := json.Marshal(store.List())
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

func createTaskHandler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)

			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)

				return
			}

			http.Error(w, "could not read request body", http.StatusBadRequest)

			return
		}

		var input struct {
			Title    string `json:"title"`
			Priority int    `json:"priority"`
		}

		if err := json.Unmarshal(body, &input, json.RejectUnknownMembers(true)); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)

			return
		}

		task, err := store.Add(input.Title, input.Priority)
		if err != nil {
			http.Error(w, "title is required and priority must be 1-3", http.StatusBadRequest)

			return
		}

		data, err := json.Marshal(task)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(data)
	}
}
