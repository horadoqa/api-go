package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-api/internal/service"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func Sum(c *gin.Context) {

	a, _ := strconv.Atoi(c.Param("a"))
	b, _ := strconv.Atoi(c.Param("b"))

	result := service.Sum(a, b)

	c.JSON(http.StatusOK, gin.H{
		"result": result,
	})
}