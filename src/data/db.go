package data

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectToDB() {
	dsn := "host=127.0.0.1 user=REDACTED password=REDACTED dbname=care4u port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	DB = db
	log.Println("Connected to Database")

	db.AutoMigrate(&User{})
	db.AutoMigrate(&UserLimits{})
}
