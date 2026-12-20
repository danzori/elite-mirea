package task

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalid  = errors.New("invalid task fields")
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("related record unavailable")
)

type Filter struct {
	Status    string
	ProjectID int64
}

type Repository interface {
	Projects(ctx context.Context) ([]Project, error)
	List(ctx context.Context, filter Filter) ([]Task, error)
	Get(ctx context.Context, taskID int64) (Task, error)
	Create(ctx context.Context, task Task) (Task, error)
	Update(ctx context.Context, task Task) (Task, error)
	Delete(ctx context.Context, taskID int64) error
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Projects(ctx context.Context) ([]Project, error) {
	return s.repo.Projects(ctx)
}

func (s *Service) List(ctx context.Context, f Filter) ([]Task, error) {
	if (f.Status != "" && !validStatus(f.Status)) || f.ProjectID < 0 {
		return nil, ErrInvalid
	}

	return s.repo.List(ctx, f)
}

func (s *Service) Get(ctx context.Context, id int64) (Task, error) {
	if id <= 0 {
		return Task{}, ErrInvalid
	}

	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, task Task) (Task, error) {
	task.Title = strings.TrimSpace(task.Title)

	if task.ProjectID <= 0 || !validTitlePriority(task) {
		return Task{}, ErrInvalid
	}

	created := Task{
		ProjectID: task.ProjectID,
		Title:     task.Title,
		Status:    "new",
		Priority:  task.Priority,
	}

	return s.repo.Create(ctx, created)
}

func (s *Service) Update(ctx context.Context, task Task) (Task, error) {
	task.Title = strings.TrimSpace(task.Title)

	if task.ID <= 0 || !validTitlePriority(task) || !validStatus(task.Status) {
		return Task{}, ErrInvalid
	}

	return s.repo.Update(ctx, task)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalid
	}

	return s.repo.Delete(ctx, id)
}

func validStatus(v string) bool {
	return v == "new" || v == "done"
}

func validTitlePriority(t Task) bool {
	return t.Title != "" && t.Priority >= 1 && t.Priority <= 3
}
