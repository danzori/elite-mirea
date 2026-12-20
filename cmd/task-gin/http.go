package main

import (
	"encoding/json/v2"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func readJSON(c *gin.Context, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		fail(c, http.StatusUnsupportedMediaType, "expected application/json")

		return false
	}

	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			fail(c, http.StatusRequestEntityTooLarge, "body too large")

			return false
		}

		fail(c, http.StatusBadRequest, "could not read request body")

		return false
	}

	if err := json.Unmarshal(body, dst, json.RejectUnknownMembers(true)); err != nil {
		fail(c, http.StatusBadRequest, "invalid JSON")

		return false
	}

	if err := binding.Validator.ValidateStruct(dst); err != nil {
		fail(c, http.StatusBadRequest, "invalid fields")

		return false
	}

	return true
}

func baseRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.HandleMethodNotAllowed = true

	router.NoRoute(
		func(c *gin.Context) {
			fail(c, http.StatusNotFound, "route not found")
		},
	)

	router.NoMethod(
		func(c *gin.Context) {
			fail(c, http.StatusMethodNotAllowed, "method not allowed")
		},
	)

	router.GET(
		"/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		},
	)

	return router
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func parseID(s string) (int64, bool) {
	id, err := strconv.ParseInt(s, 10, 64)

	return id, err == nil && id > 0
}

func validStatus(s string) bool {
	return s == "new" || s == "done"
}
