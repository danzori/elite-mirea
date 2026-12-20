package httpapi

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/danzori/elite-mirea/internal/task"
)

type handler struct {
	service *task.Service
}

func New(service *task.Service) *gin.Engine {
	h := handler{
		service: service,
	}
	router := baseRouter()
	api := router.Group("/api/v1")

	api.GET("/projects", h.projects)
	api.GET("/tasks", h.list)
	api.GET("/tasks/:id", h.get)
	api.POST("/tasks", h.create)
	api.PUT("/tasks/:id", h.update)
	api.DELETE("/tasks/:id", h.delete)

	return router
}

func (h handler) projects(c *gin.Context) {
	projects, err := h.service.Projects(c.Request.Context())
	if err != nil {
		report(c, err)

		return
	}

	c.JSON(200, projects)
}

func (h handler) list(c *gin.Context) {
	filter := task.Filter{
		Status: c.Query("status"),
	}

	if rawProjectID, exists := c.GetQuery("project_id"); exists {
		projectID, ok := parseID(rawProjectID)
		if !ok {
			fail(c, http.StatusBadRequest, "invalid project_id")

			return
		}

		filter.ProjectID = projectID
	}

	tasks, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		report(c, err)

		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h handler) get(c *gin.Context) {
	id, ok := parseID(c.Param("id"))
	if !ok {
		fail(c, http.StatusBadRequest, "invalid id")

		return
	}

	found, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		report(c, err)

		return
	}

	c.JSON(http.StatusOK, found)
}

func (h handler) create(c *gin.Context) {
	var req createRequest
	if !readJSON(c, &req) {
		return
	}

	created, err := h.service.Create(
		c.Request.Context(), task.Task{
			ProjectID: req.ProjectID,
			Title:     req.Title,
			Priority:  req.Priority,
		},
	)
	if err != nil {
		report(c, err)

		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h handler) update(c *gin.Context) {
	id, ok := parseID(c.Param("id"))
	if !ok {
		fail(c, http.StatusBadRequest, "invalid id")

		return
	}

	var req updateRequest
	if !readJSON(c, &req) {
		return
	}

	updated, err := h.service.Update(
		c.Request.Context(), task.Task{
			ID:       id,
			Title:    req.Title,
			Status:   req.Status,
			Priority: req.Priority,
		},
	)
	if err != nil {
		report(c, err)

		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h handler) delete(c *gin.Context) {
	id, ok := parseID(c.Param("id"))
	if !ok {
		fail(c, http.StatusBadRequest, "invalid id")

		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		report(c, err)

		return
	}

	c.Status(http.StatusNoContent)
}

func report(c *gin.Context, err error) {
	switch {
	case errors.Is(err, task.ErrInvalid):
		fail(c, http.StatusBadRequest, err.Error())

	case errors.Is(err, task.ErrNotFound):
		fail(c, http.StatusNotFound, "record not found")

	case errors.Is(err, task.ErrConflict):
		fail(c, http.StatusConflict, "related record unavailable")

	default:
		log.Print("request failed")
		fail(c, http.StatusInternalServerError, "internal server error")
	}
}
