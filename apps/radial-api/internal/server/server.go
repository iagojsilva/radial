package server

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	t "radial/internal/task"
)

type UpdatableTask struct {
	Description string `json:"description"`
	Status      string `json:"status"`
}

type TaskDescription struct {
	Description string `json:"description"`
}

type Handler struct {
	Route       string
	Method      string
	HandlerFunc gin.HandlerFunc
}

// TODO: Refactor method to be enum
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
			c.JSON(500, gin.H{"error": err.Error()})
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

	// Create one task handler
	createOneTaskFunc := func(c *gin.Context) {
		rawBody, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		var taskDescription TaskDescription

		err = json.Unmarshal(rawBody, &taskDescription)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		task, err := taskService.Add(taskDescription.Description)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, task)
	}
	createOneTaskHandler := NewHandler("/tasks/:id", "POST", createOneTaskFunc)
	handlers = append(handlers, createOneTaskHandler)

	// update one task handler
	updateOneTaskFunc := func(c *gin.Context) {
		rawID := c.Param("id")
		id, err := strconv.Atoi(rawID)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		rawBody, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		var updatableTask UpdatableTask

		err = json.Unmarshal(rawBody, &updatableTask)
		if err != nil {
			c.JSON(400, gin.H{"error": "malformed entity: " + err.Error()})
			return
		}

		var description *string
		if updatableTask.Description != "" {
			description = &updatableTask.Description
		}

		var status *string
		if updatableTask.Status != "" {
			if err = t.ValidateStatus(updatableTask.Status); err != nil {
				c.JSON(400, gin.H{"error": "Status is not valid"})
				return
			}
			status = &updatableTask.Status
		}

		err = taskService.Update(id, description, status)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"error": nil})
	}
	updateOneTaskHandler := NewHandler("/tasks/:id", "PUT", updateOneTaskFunc)
	handlers = append(handlers, updateOneTaskHandler)

	return handlers
}

func Serve(port int, handlers []Handler) error {
	fmt.Printf("Serving the application on port %d\n", port)

	// Create a Gin router with default middleware (logger and recovery)
	router := gin.Default()
	router.Use(cors.Default()) // All origins allowed by default

	for _, handler := range handlers {
		switch handler.Method {
		case "GET":
			router.GET(handler.Route, handler.HandlerFunc)
		case "POST":
			router.POST(handler.Route, handler.HandlerFunc)
		case "PUT":
			router.PUT(handler.Route, handler.HandlerFunc)
		default:
			return fmt.Errorf("Method not implemented: %s\n", handler.Method)
		}
	}

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	router.Run(addr)
	return nil
}
