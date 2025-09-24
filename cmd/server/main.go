package main

import (
	"fmt"
	"go-gin-swagger-template/internal/routes"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title User Profile Service
// @version 1.0
// @description A simple REST API template in Go with Gin + Swagger
// @host localhost:8080
// @BasePath /
func main() {
	r := gin.Default()

	// Register routes
	routes.Register(r)

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Print helpful logs
	fmt.Println("🚀 User Profile Service started!")
	fmt.Println("📖 Swagger docs: /swagger/index.html")
	fmt.Println("💡 Health check: /healthz")
	fmt.Println("👥 User APIs: POST /users | GET /users | GET /users/{id}")

	// Start server
	r.Run(":8080")
}
