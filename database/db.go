package database

import (
	"database/sql"
	"log"

	"go-transactions-api/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
)

var DB *gorm.DB

func ConnectDB() {
	// Conectar usando modernc.org/sqlite (pure Go, não requer CGO)
	sqlDB, err := sql.Open("sqlite", "transactions.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Criar conexão GORM usando Dialector com a conexão SQL existente
	DB, err = gorm.Open(sqlite.Dialector{Conn: sqlDB}, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate models
	err = DB.AutoMigrate(&models.User{}, &models.Balance{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database connected and migrated successfully")
}
