package models

// User represents a user profile in the system
type User struct {
	// ID is a UUID string to keep things simple and interoperable with other services.
	// We use a string rather than gorm.Model to avoid unexpected integer primary key semantics.
	ID    string `json:"id" gorm:"primaryKey;type:uuid"`
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email;uniqueIndex"`
	Role  string `json:"role" binding:"required"`
}
