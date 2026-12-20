package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type createRequest struct {
	Title    string `binding:"required"             json:"title"`
	Priority int    `binding:"required,min=1,max=3" json:"priority"`
}

func newRouter(store *Store) *gin.Engine {
	r := baseRouter()
	api := r.Group("/api/v1")

	api.GET("/tasks", listTasks(store))
	api.GET("/tasks/:id", getTask(store))
	api.POST("/tasks", createTask(store))

	return r
}

func listTasks(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		if status != "" && !validStatus(status) {
			fail(c, http.StatusBadRequest, "invalid status")

			return
		}

		c.JSON(http.StatusOK, store.list(status))
	}
}

func getTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			fail(c, http.StatusBadRequest, "invalid id")

			return
		}

		task, ok := store.get(id)
		if !ok {
			fail(c, http.StatusNotFound, "task not found")

			return
		}

		c.JSON(http.StatusOK, task)
	}
}

func createTask(store *Store) gin.HandlerFunc {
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

		task := store.add(title, req.Priority)
		c.JSON(http.StatusCreated, task)
	}
}
