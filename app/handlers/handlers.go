package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
}

var users = []User{
	{ID: 1, Name: "John Doe", Email: "john@example.com"},
	{ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
}
var nextID = 3

func GetUsers(c *gin.Context) {
	log.Info().
		Str("method", c.Request.Method).
		Str("path", c.Request.URL.Path).
		Msg("Fetching all users")

	if len(users) == 0 {
		log.Warn().Msg("No users found in database")
		c.JSON(http.StatusOK, gin.H{
			"message": "No users found",
			"data":    []User{},
		})
		return
	}

	log.Info().
		Int("user_count", len(users)).
		Msg("Successfully retrieved users")

	c.JSON(http.StatusOK, gin.H{
		"message": "Users retrieved successfully",
		"data":    users,
	})
}

func GetUserByID(c *gin.Context) {
	idParam := c.Param("id")

	log.Info().
		Str("method", c.Request.Method).
		Str("path", c.Request.URL.Path).
		Str("user_id", idParam).
		Msg("Fetching user by ID")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Error().
			Err(err).
			Str("invalid_id", idParam).
			Msg("Invalid user ID format")

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	// Cari user berdasarkan ID
	for _, user := range users {
		if user.ID == id {
			log.Info().
				Int("user_id", id).
				Str("user_name", user.Name).
				Msg("User found successfully")

			c.JSON(http.StatusOK, gin.H{
				"message": "User found",
				"data":    user,
			})
			return
		}
	}

	log.Warn().
		Int("user_id", id).
		Msg("User not found")

	c.JSON(http.StatusNotFound, gin.H{
		"error": "User not found",
	})
}

func CreateUser(c *gin.Context) {
	var newUser User

	log.Info().
		Str("method", c.Request.Method).
		Str("path", c.Request.URL.Path).
		Msg("Creating new user")

	if err := c.ShouldBindJSON(&newUser); err != nil {
		log.Error().
			Err(err).
			Msg("Invalid request payload for creating user")

		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	newUser.ID = nextID
	nextID++
	users = append(users, newUser)

	log.Info().
		Int("user_id", newUser.ID).
		Str("user_name", newUser.Name).
		Str("user_email", newUser.Email).
		Msg("User created successfully")

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"data":    newUser,
	})
}

func UpdateUser(c *gin.Context) {
	idParam := c.Param("id")

	log.Info().
		Str("method", c.Request.Method).
		Str("path", c.Request.URL.Path).
		Str("user_id", idParam).
		Msg("Updating user")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Error().
			Err(err).
			Str("invalid_id", idParam).
			Msg("Invalid user ID format for update")

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	var updatedUser User
	if err := c.ShouldBindJSON(&updatedUser); err != nil {
		log.Error().
			Err(err).
			Int("user_id", id).
			Msg("Invalid request payload for updating user")

		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request payload",
			"details": err.Error(),
		})
		return
	}

	for i, user := range users {
		if user.ID == id {
			updatedUser.ID = id
			users[i] = updatedUser

			log.Info().
				Int("user_id", id).
				Str("old_name", user.Name).
				Str("new_name", updatedUser.Name).
				Str("new_email", updatedUser.Email).
				Msg("User updated successfully")

			c.JSON(http.StatusOK, gin.H{
				"message": "User updated successfully",
				"data":    updatedUser,
			})
			return
		}
	}

	log.Warn().
		Int("user_id", id).
		Msg("User not found for update")

	c.JSON(http.StatusNotFound, gin.H{
		"error": "User not found",
	})
}

func DeleteUser(c *gin.Context) {
	idParam := c.Param("id")

	log.Info().
		Str("method", c.Request.Method).
		Str("path", c.Request.URL.Path).
		Str("user_id", idParam).
		Msg("Deleting user")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		log.Error().
			Err(err).
			Str("invalid_id", idParam).
			Msg("Invalid user ID format for delete")

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)

			log.Info().
				Int("user_id", id).
				Str("user_name", user.Name).
				Msg("User deleted successfully")

			c.JSON(http.StatusOK, gin.H{
				"message": "User deleted successfully",
			})
			return
		}
	}

	log.Warn().
		Int("user_id", id).
		Msg("User not found for delete")

	c.JSON(http.StatusNotFound, gin.H{
		"error": "User not found",
	})
}

func HealthCheck(c *gin.Context) {
	log.Debug().Msg("Health check endpoint accessed")

	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"message": "Server is running",
	})
}

func ErrorDemo(c *gin.Context) {
	log.Info().Msg("Error demo endpoint accessed")
	errorType := c.Query("type")

	switch errorType {
	case "panic":
		log.Error().Msg("Simulating panic error")
		panic("This is a simulated panic!")
	case "database":
		log.Error().
			Str("error_type", "database").
			Str("operation", "SELECT * FROM users").
			Msg("Database connection failed")

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database connection failed",
		})
	case "validation":
		log.Warn().
			Str("error_type", "validation").
			Str("field", "email").
			Msg("Validation error occurred")

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Validation failed",
			"field": "email",
		})
	default:
		log.Info().Msg("Unknown error type, returning success")
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Error demo - use ?type=panic|database|validation. You used: %s", errorType),
		})
	}
}
