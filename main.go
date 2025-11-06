package main

import (
	"go-transactions-api/database"
	"go-transactions-api/routes"
	"go-transactions-api/models"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	database.ConnectDB()
	database.DB.AutoMigrate(&models.User{}, &models.Balance{}, &models.Transaction{})
	routes.SetupRoutes(app)
	app.Listen(":3000")
}

