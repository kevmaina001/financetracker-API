package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/config"
	"github.com/example/financetracker/internal/db"
	"github.com/example/financetracker/internal/models"
	"github.com/example/financetracker/internal/routes"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	dbConn, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}

	autoMigrate(dbConn)

	app := fiber.New()

	routes.Register(app, cfg, dbConn)

	port := cfg.Port
	if port == "" {
		port = os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
	}
	log.Printf("listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}

func autoMigrate(db *gorm.DB) {
	db.AutoMigrate(&models.User{}, &models.Transaction{}, &models.Category{}, &models.Goal{}, &models.Budget{})
}
