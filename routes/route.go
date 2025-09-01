package routes

import "github.com/gin-gonic/gin"

// Register all ur routes
func RegisterRouter(r *gin.Engine) {
	userRoutes(r)
	expensiveRoutes(r)
	healthRoutes(r)
}
