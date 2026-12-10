package tasks

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	ErrNotFound = errors.New("задача не найдена")
	ErrInvalid  = errors.New("неверные данные задачи")
)

type Status string

const (
	StatusNew  Status = "new"
	StatusDone Status = "done"
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Status   Status `json:"status"`
	Priority int    `json:"priority"`
}

type State struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

type MemoryStore struct {
	tasks  []Task
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1}
}

func (s *MemoryStore) Add(title string, priority int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" || priority < 1 || priority > 3 {
		return Task{}, fmt.Errorf("название или приоритет: %w", ErrInvalid)
	}

	task := Task{ID: s.nextID, Title: title, Status: StatusNew, Priority: priority}
	s.tasks = append(s.tasks, task)
	s.nextID++

	return task, nil
}

func (s *MemoryStore) Get(id int) (Task, error) {
	index := s.indexByID(id)
	if index < 0 {
		return Task{}, fmt.Errorf("id %d: %w", id, ErrNotFound)
	}

	return s.tasks[index], nil
}

func (s *MemoryStore) Complete(id int) error {
	index := s.indexByID(id)
	if index < 0 {
		return fmt.Errorf("id %d: %w", id, ErrNotFound)
	}

	s.tasks[index].Status = StatusDone

	return nil
}

func (s *MemoryStore) Delete(id int) error {
	index := s.indexByID(id)
	if index < 0 {
		return fmt.Errorf("id %d: %w", id, ErrNotFound)
	}

	s.tasks = slices.Delete(s.tasks, index, index+1)

	return nil
}

func (s *MemoryStore) List() []Task {
	return append([]Task(nil), s.tasks...)
}

func (s *MemoryStore) Snapshot() State {
	return State{NextID: s.nextID, Tasks: s.List()}
}

func (s State) Validate() error {
	if s.NextID < 1 {
		return fmt.Errorf("next_id должен быть положительным: %w", ErrInvalid)
	}

	seen := make(map[int]struct{}, len(s.Tasks))
	for _, task := range s.Tasks {
		if task.ID < 1 || task.ID >= s.NextID {
			return fmt.Errorf("id %d вне диапазона [1, %d): %w", task.ID, s.NextID, ErrInvalid)
		}

		if _, ok := seen[task.ID]; ok {
			return fmt.Errorf("повторный id %d: %w", task.ID, ErrInvalid)
		}

		title := strings.TrimSpace(task.Title)
		if title == "" || title != task.Title {
			return fmt.Errorf("задача %d: некорректное название: %w", task.ID, ErrInvalid)
		}

		if task.Priority < 1 || task.Priority > 3 {
			return fmt.Errorf("задача %d: приоритет %d вне диапазона 1-3: %w", task.ID, task.Priority, ErrInvalid)
		}

		if task.Status != StatusNew && task.Status != StatusDone {
			return fmt.Errorf("задача %d: неизвестный статус %q: %w", task.ID, task.Status, ErrInvalid)
		}

		seen[task.ID] = struct{}{}
	}

	return nil
}

func (s *MemoryStore) Restore(state State) error {
	if err := state.Validate(); err != nil {
		return err
	}

	s.tasks = slices.Clone(state.Tasks)
	s.nextID = state.NextID

	return nil
}

func (s *MemoryStore) indexByID(id int) int {
	return slices.IndexFunc(
		s.tasks, func(task Task) bool {
			return task.ID == id
		},
	)
}
