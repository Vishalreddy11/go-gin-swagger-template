package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-gin-swagger-template/internal/handlers"
)

func Register(r *gin.Engine, db *gorm.DB) {
	// initialize handlers with DB
	handlers.SetDB(db)

	// Root landing page
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":       "Welcome to User Profile Service 🚀",
			"swagger_docs":  "/swagger/index.html",
			"health_check":  "/healthz",
			"user_endpoints": []string{
				"POST /users", 
				"GET /users", 
				"GET /users/{id}",
			},
		})
	})

	// Health
	r.GET("/healthz", handlers.HealthCheck)

	// User endpoints
	r.POST("/users", handlers.CreateUser)
	r.GET("/users/:id", handlers.GetUser)
	r.GET("/users", handlers.ListUsers)
}