package server

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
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

func MakeTasksHandlers(taskService *t.TaskService) []Handler {
	handlers := []Handler{}

	// Get one task handler
	getOneTaskFunc := func(c *gin.Context) {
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
	getOneTaskHandler := NewHandler("/tasks/:id", "GET", getOneTaskFunc)
	handlers = append(handlers, getOneTaskHandler)

	// Get all tasks handler
	getAllTasksFunc := func(c *gin.Context) {
		tasks, err := taskService.GetAll()
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, tasks)
	}
	getAllTasksHandler := NewHandler("/tasks", "GET", getAllTasksFunc)

	handlers = append(handlers, getAllTasksHandler)
	return handlers
}

func Serve(port int, handlers []Handler) error {
	fmt.Printf("Serving the application on port %d\n", port)

	// Create a Gin router with default middleware (logger and recovery)
	router := gin.Default()
	router.Use(cors.Default()) // All origins allowed by default

	for _, handler := range handlers {
		router.GET(handler.Route, handler.HandlerFunc)
	}

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	router.Run(addr)
	return nil
}
