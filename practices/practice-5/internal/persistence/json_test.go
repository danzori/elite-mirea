package persistence_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danzori/practices/practice-5/internal/persistence"
	"github.com/danzori/practices/practice-5/internal/tasks"
)

func TestRoundTripAndNextID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := tasks.NewMemoryStore()

	first, err := store.Add("Изучить Go", 2)
	if err != nil {
		t.Fatal(err)
	}

	_, _ = store.Add("Написать API", 3)
	if err := store.Complete(first.ID); err != nil {
		t.Fatal(err)
	}

	if err := store.Delete(first.ID); err != nil {
		t.Fatal(err)
	}

	if err := persistence.Save(path, store.Snapshot()); err != nil {
		t.Fatal(err)
	}

	got, err := persistence.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	restored := tasks.NewMemoryStore()
	if err := restored.Restore(got); err != nil {
		t.Fatal(err)
	}

	if len(restored.List()) != 1 || restored.List()[0].Title != "Написать API" {
		t.Fatalf("unexpected tasks: %+v", restored.List())
	}

	newTask, err := restored.Add("Третья", 1)
	if err != nil || newTask.ID != 3 {
		t.Fatalf("ID after restart: %+v, %v", newTask, err)
	}
}

func TestLoadScenarios(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		wantErr bool
	}{
		{name: "empty file", wantErr: true},
		{name: "invalid json", content: "{oops", wantErr: true},
		{name: "trailing value", file: "trailing-value.json", wantErr: true},
		{name: "unknown field", file: "unknown-field.json", wantErr: true},
		{name: "invalid id counter", file: "invalid-id-counter.json", wantErr: true},
		{name: "duplicate id", file: "duplicate-id.json", wantErr: true},
		{name: "invalid status", file: "invalid-status.json", wantErr: true},
		{name: "zero priority", file: "zero-priority.json", wantErr: true},
		{name: "next id equals max id", file: "next-id-equals-max-id.json", wantErr: true},
		{name: "empty title", file: "empty-title.json", wantErr: true},
		{name: "valid empty", file: "valid-empty.json"},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				var path string

				if tt.file != "" {
					path = filepath.Join("testdata", tt.file)
				} else {
					path = filepath.Join(t.TempDir(), "tasks.json")
					if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
						t.Fatal(err)
					}
				}

				_, err := persistence.Load(path)
				if (err != nil) != tt.wantErr {
					t.Fatalf("Load(%q) error %v, expected an error: %t", path, err, tt.wantErr)
				}
			},
		)
	}
}

func TestMissingFileIsNewStore(t *testing.T) {
	state, err := persistence.Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil || state.NextID != 1 || len(state.Tasks) != 0 {
		t.Fatalf("got %+v, %v", state, err)
	}
}

func TestInvalidStateDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := persistence.Save(path, tasks.State{NextID: 0})
	if !errors.Is(err, tasks.ErrInvalid) {
		t.Fatalf("expected ErrInvalid: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(content)) != "original" {
		t.Fatalf("file changed: %q; err=%v", content, err)
	}
}
