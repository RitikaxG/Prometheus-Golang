package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func expensiveRoutes(r *gin.Engine) {
	expensive := r.Group("/expensive")

	expensive.GET("/cpu", func(c *gin.Context) {
		sum := 0
		for i := 0; i < 100000000; i++ {
			sum += i
		}

		c.JSON(http.StatusOK, gin.H{"message": "Sum completed", "sum": sum})
	})

	expensive.GET("/timer", func(c *gin.Context) {
		time.Sleep(3 * time.Second)
		c.JSON(http.StatusOK, gin.H{"message": "Timer Over"})
	})
}
