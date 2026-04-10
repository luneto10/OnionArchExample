package main

import (
	"OnionArch/internal/infrastructure/config"
	"OnionArch/internal/infrastructure/di"
	"log"

	_ "OnionArch/docs"

	"github.com/joho/godotenv"
)

// @title Task Management API
// @version 1.0
// @description This is a sample Onion Architecture server.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default environment values")
		log.Println(err.Error())
	}
	cfg := config.LoadConfig()

	router, err := di.InitializeTaskApi(cfg)
	if err != nil {
		log.Fatal("DI Initialization failed: ", err)
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to run server: ", err)
	}

}
