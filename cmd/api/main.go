package main

import (
	"github.com/gin-gonic/gin"

	"go-api/internal/handlers"
)

func main() {

	router := gin.Default()

	router.GET("/health", handlers.HealthCheck)
	router.GET("/sum/:a/:b", handlers.Sum)

	router.Run(":8080")
}