package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-gin-swagger-template/internal/models"
)

// In-memory storage (for demo only)
var users = make(map[string]models.User)

// CreateUser godoc
// @Summary Create a new user
// @Description Add a new user profile
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.User true "User Profile"
// @Success 201 {object} models.User
// @Failure 400 {string} string "Bad Request"
// @Router /users [post]
func CreateUser(c *gin.Context) {
	var req models.User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ID = uuid.New().String()
	users[req.ID] = req

	c.JSON(http.StatusCreated, req)
}

// GetUser godoc
// @Summary Get a user by ID
// @Description Returns a user profile
// @Tags users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.User
// @Failure 404 {string} string "Not Found"
// @Router /users/{id} [get]
func GetUser(c *gin.Context) {
	id := c.Param("id")
	user, exists := users[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// ListUsers godoc
// @Summary List all users
// @Description Returns all user profiles
// @Tags users
// @Produce json
// @Success 200 {array} models.User
// @Router /users [get]
func ListUsers(c *gin.Context) {
	result := []models.User{}
	for _, u := range users {
		result = append(result, u)
	}
	c.JSON(http.StatusOK, result)
}
