package main

import (
    "fmt"

    "github.com/gin-gonic/gin"
	"go-gin-swagger-template/internal/routes"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

    // 👇 import the generated docs package (path must match your module)
    docs "go-gin-swagger-template/api/docs"
)
// If we have DBHOST, DBPASS, DBUSER, and we are able to establish connection, then everthing is stored in DB.
// We should also Create a Table Automatically, using auto-migrate and GORM.
//

func main() {
    r := gin.Default()

    // Optional runtime tweaks
    docs.SwaggerInfo.BasePath = "/"
    docs.SwaggerInfo.Host = "localhost:8080" // useful if behind proxy; optional
    // docs.SwaggerInfo.Schemes = []string{"http"}

    // your routes
    routes.Register(r)

    // swagger endpoint
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    fmt.Println("➡  Swagger docs: http://localhost:8080/swagger/index.html")
    r.Run(":8080")
}