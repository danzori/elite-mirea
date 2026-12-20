package postgresrepo

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/danzori/elite-mirea/internal/task"
)

type Repo struct {
	db *gorm.DB
}

var _ task.Repository = (*Repo)(nil)

func New(db *gorm.DB) *Repo {
	return &Repo{
		db: db,
	}
}

func (r *Repo) Projects(ctx context.Context) ([]task.Project, error) {
	projects := make([]task.Project, 0)
	err := r.db.WithContext(ctx).
		Order("id ASC").
		Find(&projects).
		Error

	return projects, translate(err)
}

func (r *Repo) List(ctx context.Context, f task.Filter) ([]task.Task, error) {
	query := r.db.WithContext(ctx).
		Preload("Project").
		Order("id ASC")

	if f.Status != "" {
		query = query.Where("status = ?", f.Status)
	}

	if f.ProjectID > 0 {
		query = query.Where("project_id = ?", f.ProjectID)
	}

	tasks := make([]task.Task, 0)
	err := query.Find(&tasks).Error

	return tasks, translate(err)
}

func (r *Repo) Get(ctx context.Context, id int64) (task.Task, error) {
	var t task.Task

	err := r.db.WithContext(ctx).
		Preload("Project").
		First(&t, id).
		Error

	return t, translate(err)
}

func (r *Repo) Create(ctx context.Context, t task.Task) (task.Task, error) {
	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			if err := tx.First(&t.Project, t.ProjectID).Error; err != nil {
				return err
			}

			return tx.Omit("Project").Create(&t).Error
		},
	)

	return t, translate(err)
}

func (r *Repo) Update(ctx context.Context, t task.Task) (task.Task, error) {
	var updated task.Task

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			result := tx.Model(&task.Task{}).
				Where("id = ?", t.ID).
				Updates(
					map[string]any{
						"title":    t.Title,
						"status":   t.Status,
						"priority": t.Priority,
					},
				)
			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}

			return tx.Preload("Project").First(&updated, t.ID).Error
		},
	)

	return updated, translate(err)
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&task.Task{}, id)
	if result.Error != nil {
		return translate(result.Error)
	}

	if result.RowsAffected == 0 {
		return task.ErrNotFound
	}

	return nil
}

func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return task.ErrNotFound

	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return task.ErrConflict

	default:
		return err
	}
}
