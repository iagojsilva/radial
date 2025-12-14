package server

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	t "radial/internal/task"
)

type Handler struct {
	Route       string
	Method      string
	HandlerFunc gin.HandlerFunc
}

func NewHandler(route, method string, handlerFunc gin.HandlerFunc) Handler {
	return Handler{
		Route:       route,
		Method:      method,
		HandlerFunc: handlerFunc,
	}
}

func MakeTasksEndpoints(taskService *t.TaskService) []Handler {
	handlers := []Handler{}

	// Read Task
	readTaskFunc := func(c *gin.Context) {
		rawID := c.Param("id")
		id, err := strconv.Atoi(rawID)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		task, found, err := taskService.Get(id)
		if !found {
			c.JSON(404, gin.H{})
			return
		}
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, task)
	}
	readTaskHandler := NewHandler("/tasks/:id", "GET", readTaskFunc)

	handlers = append(handlers, readTaskHandler)
	return handlers
}

func Serve(port int, handlers []Handler) error {
	fmt.Printf("Serving the application on port %d\n", port)

	// Create a Gin router with default middleware (logger and recovery)
	router := gin.Default()

	for _, handler := range handlers {
		router.GET(handler.Route, handler.HandlerFunc)
	}

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	router.Run(addr)
	return nil
}
