package database

import (
	"fmt"
	"log"
	"os"

	"github.com/Ypendiy/Restaurant/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func Connect() *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5433"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "restaurant"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("не удалось подключиться к базе данных: ", err)
	}
	log.Println("Подключение к базе данных установлено")
	return db
}

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.Table{},
		&models.Dish{},
		&models.Reservation{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("ошибка миграции: ", err)
	}
	log.Println("Миграция выполнена")
}

func Seed(db *gorm.DB) {
	var count int64

	db.Model(&models.Table{}).Count(&count)
	if count == 0 {
		tables := []models.Table{
			{Number: 1, Seats: 2, Status: "free"},
			{Number: 2, Seats: 4, Status: "free"},
			{Number: 3, Seats: 6, Status: "free"},
		}
		db.Create(&tables)
	}

	db.Model(&models.Dish{}).Count(&count)
	if count == 0 {
		dishes := []models.Dish{
			{Name: "Цезарь с курицей", Description: "Салат с курицей и сухариками", Price: 450, Category: "Салаты"},
			{Name: "Борщ", Description: "Борщ со сметаной", Price: 320, Category: "Супы"},
			{Name: "Стейк рибай", Description: "Говяжий стейк на гриле", Price: 1800, Category: "Горячее"},
			{Name: "Морс клюквенный", Description: "Домашний морс", Price: 150, Category: "Напитки"},
		}
		db.Create(&dishes)
	}
}
