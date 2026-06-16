package main

import (
	"log"

	"contracts-service/config"
	"contracts-service/db"
	"contracts-service/models"
	"contracts-service/router"
)

func main() {
	cfg := config.Load()

	database := db.Init(cfg)

	// Автомиграция: создаёт/обновляет таблицы если нет
	if err := database.AutoMigrate(
		&models.ContractTemplate{},
		&models.Contract{},
	); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	r := router.Setup(database, cfg)

	log.Printf("✓ Contracts service running on :%s", cfg.Port)
	log.Fatal(r.Run(":" + cfg.Port))
}
