package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func userRoutes(r *gin.Engine) {
	users := r.Group("/users")
	users.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "hello user"})
	})
}
