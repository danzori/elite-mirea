package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project

	err := db.WithContext(ctx).
		Order("id ASC").
		Find(&projects).
		Error
	if err != nil {
		return nil, fmt.Errorf("получение проектов: %w", err)
	}

	return projects, nil
}

func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task

	err := db.WithContext(ctx).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).
		Error
	if err != nil {
		return nil, fmt.Errorf("получение задач: %w", err)
	}

	return tasks, nil
}

func listProjectTasks(ctx context.Context, db *gorm.DB, projectID int64) ([]Task, error) {
	var tasks []Task

	err := db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).
		Error
	if err != nil {
		return nil, fmt.Errorf("получение задач проекта %d: %w", projectID, err)
	}

	return tasks, nil
}

func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task

	err := db.WithContext(ctx).
		Preload("Project").
		First(&task, id).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("id %d: %w", id, ErrTaskNotFound)
		}

		return Task{}, fmt.Errorf("получение задачи %d: %w", id, err)
	}

	return task, nil
}

func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	title, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, err
	}

	var project Project

	if err := db.WithContext(ctx).First(&project, projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("id %d: %w", projectID, ErrProjectNotFound)
		}

		return Task{}, fmt.Errorf("получение проекта %d: %w", projectID, err)
	}

	task := Task{
		ProjectID: projectID,
		Title:     title,
		Status:    StatusNew,
		Priority:  priority,
	}

	if err := db.WithContext(ctx).Create(&task).Error; err != nil {
		return Task{}, fmt.Errorf("создание задачи: %w", err)
	}

	task.Project = project

	return task, nil
}

func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).
		Model(&Task{}).
		Where("id = ?", id).
		Update("status", StatusDone)
	if result.Error != nil {
		return fmt.Errorf("завершение задачи %d: %w", id, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("id %d: %w", id, ErrTaskNotFound)
	}

	return nil
}

func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).Delete(&Task{}, id)
	if result.Error != nil {
		return fmt.Errorf("удаление задачи %d: %w", id, result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("id %d: %w", id, ErrTaskNotFound)
	}

	return nil
}
