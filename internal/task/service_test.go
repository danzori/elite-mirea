package task

import (
	"context"
	"errors"
	"testing"
)

const createdTaskID int64 = 10

type createRepo struct {
	Repository

	calls int
	input Task
	err   error
}

func (r *createRepo) Create(_ context.Context, t Task) (Task, error) {
	r.calls++
	r.input = t
	t.ID = createdTaskID

	return t, r.err
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name      string
		input     Task
		wantCalls int
		wantErr   error
	}{
		{
			name: "whitespace",
			input: Task{
				ProjectID: 1,
				Title:     " \t",
				Priority:  1,
			},
			wantErr: ErrInvalid,
		},
		{
			name: "priority zero",
			input: Task{
				ProjectID: 1,
				Title:     "Task",
				Priority:  0,
			},
			wantErr: ErrInvalid,
		},
		{
			name: "priority four",
			input: Task{
				ProjectID: 1,
				Title:     "Task",
				Priority:  4,
			},
			wantErr: ErrInvalid,
		},
		{
			name: "invalid project",
			input: Task{
				Title:    "Task",
				Priority: 1,
			},
			wantErr: ErrInvalid,
		},
		{
			name: "normalizes",
			input: Task{
				ID:        99,
				ProjectID: 1,
				Title:     " Task ",
				Priority:  3,
				Status:    "done",
			},
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				repo := &createRepo{}
				created, err := New(repo).Create(context.Background(), tt.input)

				if repo.calls != tt.wantCalls {
					t.Errorf("repository calls = %d, want %d", repo.calls, tt.wantCalls)
				}

				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}

				if tt.wantErr != nil {
					return
				}

				if created.ID != createdTaskID {
					t.Errorf("created task ID = %d, want %d", created.ID, createdTaskID)
				}

				if repo.input.Title != "Task" || repo.input.Status != "new" || repo.input.ID != 0 {
					t.Errorf("repository input = %+v, want title %q, status %q, ID 0", repo.input, "Task", "new")
				}
			},
		)
	}
}

func TestCreatePropagatesRepositoryError(t *testing.T) {
	repo := &createRepo{err: ErrNotFound}
	input := Task{ProjectID: 1, Title: "Task", Priority: 1}

	_, err := New(repo).Create(t.Context(), input)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want %v", err, ErrNotFound)
	}

	if repo.calls != 1 {
		t.Errorf("repository calls = %d, want 1", repo.calls)
	}
}

type updateRepo struct {
	Repository

	calls int
}

func (r *updateRepo) Update(_ context.Context, task Task) (Task, error) {
	r.calls++

	return task, nil
}

func TestUpdateRejectsInvalidStatus(t *testing.T) {
	repo := &updateRepo{}
	service := New(repo)

	_, err := service.Update(
		t.Context(), Task{
			ID:       1,
			Title:    "Task",
			Status:   "unknown",
			Priority: 2,
		},
	)

	if !errors.Is(err, ErrInvalid) {
		t.Errorf("error = %v, want %v", err, ErrInvalid)
	}

	if repo.calls != 0 {
		t.Errorf("repository calls = %d, want 0", repo.calls)
	}
}
