package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"go-gin-swagger-template/internal/models"
	"go-gin-swagger-template/internal/routes"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// DB config from env
	dbHost := os.Getenv("DBHOST")
	dbPort := os.Getenv("DBPORT")
	dbUser := os.Getenv("DBUSER")
	dbPass := os.Getenv("DBPASS")
	dbName := os.Getenv("DBNAME")
	if dbPort == "" {
		dbPort = "5432"
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		dbHost, dbUser, dbPass, dbName, dbPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("❌ Auto-migrate failed: %v", err)
	}

	r := gin.Default()

	// --- REGISTER ROUTES ---
	routes.Register(r, db) // pass DB to handlers

	// --- SWAGGER ---
	// This must be AFTER other routes to avoid conflicts
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	fmt.Println("🚀 User Profile Service started at :8080")
	fmt.Println("📖 Swagger docs: /swagger/index.html")
	fmt.Println("💡 Health check: /healthz")
	fmt.Println("👥 User APIs: POST /users | GET /users | GET /users/{id}")

	// Start server
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}
