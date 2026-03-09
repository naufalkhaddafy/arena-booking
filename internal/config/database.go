package config

import (
	"fmt"
	"log"
	"os"

	"arena-sports/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database. \n", err)
		os.Exit(2)
	}

	log.Println("Database Connected")
	DB = db
	
	err = db.AutoMigrate(
		&models.User{},
		&models.Venue{},
		&models.Court{},
		&models.Booking{},
	)
	
	if err != nil {
		log.Fatal("Could not auto migrate models: ", err)
	}
	log.Println("Database Auto Migrate completed")
}
