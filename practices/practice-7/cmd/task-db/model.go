package main

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrTaskNotFound    = errors.New("задача не найдена")
	ErrProjectNotFound = errors.New("проект не найден")
	ErrInvalidTask     = errors.New("некорректные данные задачи")
)

type Status string

const (
	StatusNew  Status = "new"
	StatusDone Status = "done"
)

type Project struct {
	ID        int64 `gorm:"primaryKey"`
	Name      string
	CreatedAt time.Time
}

type Task struct {
	ID        int64 `gorm:"primaryKey"`
	ProjectID int64
	Project   Project `gorm:"foreignKey:ProjectID;references:ID"`
	Title     string
	Status    Status
	Priority  int16
	CreatedAt time.Time
}

func validateNewTask(title string, priority int16) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || priority < 1 || priority > 3 {
		return "", ErrInvalidTask
	}

	return title, nil
}
