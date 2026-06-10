package main

import (
	"Practice/internal/config"
	"Practice/internal/database"
	"Practice/internal/routes"
	"log"
)

func main() {
	// Загрузка конфига
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Ошибка загрузки конфига:", err)
	}

	// Подключение к БД
	if err := database.Connect(cfg); err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	log.Println("Подключено к PostgreSQL")

	// Настройка маршрутов с передачей конфига
	router := routes.SetupRouter(cfg)

	log.Printf("Сервер запущен на порту %s", cfg.Port)
	router.Run(":" + cfg.Port)
}
