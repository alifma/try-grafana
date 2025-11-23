package main

import (
	"os"

	"simpleapi/handlers"
	"simpleapi/logger"
	"simpleapi/middleware"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func main() {
	logger.InitLogger()
	log.Info().Msg("Starting Simple API with Zerolog")

	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()

	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.RecoveryMiddleware())

	router.GET("/health", handlers.HealthCheck)

	api := router.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.GET("/", handlers.GetUsers)
			users.GET("/:id", handlers.GetUserByID)
			users.POST("/", handlers.CreateUser)
			users.PUT("/:id", handlers.UpdateUser)
			users.DELETE("/:id", handlers.DeleteUser)
		}

		api.GET("/error-demo", handlers.ErrorDemo)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Info().
		Str("port", port).
		Str("environment", getEnv()).
		Msg("Server starting")

	if err := router.Run(":" + port); err != nil {
		log.Fatal().
			Err(err).
			Msg("Failed to start server")
	}
}

func getEnv() string {
	env := os.Getenv("APP_ENV")
	if env == "" {
		return "development"
	}
	return env
}
