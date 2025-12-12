package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Serve(port int) error {
	fmt.Printf("Serving the application on port %d\n", port)

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	r.Run(addr)
	return nil
}
