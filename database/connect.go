package database

import (
	"fmt"
	"log"
	"os"

	"github.com/ArpitBaranwal18/blogbackend/models"
	"gorm.io/driver/mysql"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	dsn := os.Getenv("DSN")
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Could not connect to DB")
	}
	DB = database

	fmt.Println("✅ Successfully connected to DB")
	database.AutoMigrate(
		&models.User{},
		&models.Blog{},
	)

}
