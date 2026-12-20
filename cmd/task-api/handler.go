package main

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func dbError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "record not found")

	case errors.Is(err, gorm.ErrForeignKeyViolated):
		fail(c, 409, "related record unavailable")

	default:
		log.Print("database operation failed")
		fail(c, 500, "internal server error")
	}
}

func newRouter(db *gorm.DB) *gin.Engine {
	router := baseRouter()
	api := router.Group("/api/v1")

	api.GET("/projects", listProjects(db))
	api.GET("/tasks", listTasks(db))
	api.GET("/tasks/:id", getTask(db))
	api.POST("/tasks", createTask(db))
	api.PUT("/tasks/:id", updateTask(db))
	api.DELETE("/tasks/:id", deleteTask(db))

	return router
}

func listProjects(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		projects := make([]Project, 0)
		if err := db.WithContext(c.Request.Context()).Order("id ASC").Find(&projects).Error; err != nil {
			dbError(c, err)

			return
		}

		c.JSON(200, projects)
	}
}

func listTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := db.WithContext(c.Request.Context()).
			Preload("Project").
			Order("id ASC")

		status := c.Query("status")
		if status != "" {
			if !validStatus(status) {
				fail(c, http.StatusBadRequest, "invalid status")

				return
			}

			query = query.Where("status = ?", status)
		}

		if rawProjectID, exists := c.GetQuery("project_id"); exists {
			projectID, ok := parseID(rawProjectID)
			if !ok {
				fail(c, http.StatusBadRequest, "invalid project_id")

				return
			}

			query = query.Where("project_id = ?", projectID)
		}

		tasks := make([]Task, 0)
		if err := query.Find(&tasks).Error; err != nil {
			dbError(c, err)

			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			fail(c, http.StatusBadRequest, "invalid id")

			return
		}

		var task Task

		err := db.WithContext(c.Request.Context()).
			Preload("Project").
			First(&task, id).
			Error
		if err != nil {
			dbError(c, err)

			return
		}

		c.JSON(http.StatusOK, task)
	}
}

func createTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createRequest
		if !readJSON(c, &req) {
			return
		}

		title := strings.TrimSpace(req.Title)
		if title == "" {
			fail(c, http.StatusBadRequest, "title is empty")

			return
		}

		task := Task{
			ProjectID: req.ProjectID,
			Title:     title,
			Status:    "new",
			Priority:  req.Priority,
		}

		err := db.WithContext(c.Request.Context()).Transaction(
			func(tx *gorm.DB) error {
				if err := tx.First(&task.Project, req.ProjectID).Error; err != nil {
					return err
				}

				return tx.Omit("Project").Create(&task).Error
			},
		)
		if err != nil {
			dbError(c, err)

			return
		}

		c.JSON(http.StatusCreated, task)
	}
}

func updateTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			fail(c, http.StatusBadRequest, "invalid id")

			return
		}

		var req updateRequest
		if !readJSON(c, &req) {
			return
		}

		title := strings.TrimSpace(req.Title)
		if title == "" {
			fail(c, http.StatusBadRequest, "title is empty")

			return
		}

		var task Task

		err := db.WithContext(c.Request.Context()).Transaction(
			func(tx *gorm.DB) error {
				result := tx.Model(&Task{}).
					Where("id = ?", id).
					Updates(
						map[string]any{
							"title":    title,
							"status":   req.Status,
							"priority": req.Priority,
						},
					)
				if result.Error != nil {
					return result.Error
				}

				if result.RowsAffected == 0 {
					return gorm.ErrRecordNotFound
				}

				return tx.Preload("Project").First(&task, id).Error
			},
		)
		if err != nil {
			dbError(c, err)

			return
		}

		c.JSON(http.StatusOK, task)
	}
}

func deleteTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			fail(c, http.StatusBadRequest, "invalid id")

			return
		}

		result := db.WithContext(c.Request.Context()).Delete(&Task{}, id)
		if result.Error != nil {
			dbError(c, result.Error)

			return
		}

		if result.RowsAffected == 0 {
			dbError(c, gorm.ErrRecordNotFound)

			return
		}

		c.Status(http.StatusNoContent)
	}
}
