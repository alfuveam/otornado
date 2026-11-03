package database

import (
	"fmt"
	"log"
	"os"

	"otornado-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	host := os.Getenv("DATABASE_HOST")
	port := os.Getenv("DATABASE_PORT")
	user := os.Getenv("DATABASE_USER")
	password := os.Getenv("DATABASE_PASSWORD")
	dbname := os.Getenv("DATABASE_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database! \n", err.Error())
	}

	log.Println("Database connection successfully opened")

	// AutoMigrate database models to sync schema changes
	if err := DB.AutoMigrate(&models.User{}, &models.Report{}, &models.ReportPage{}, &models.Template{}, &models.TemplateVersion{}, &models.ElNinoIndex{}, &models.ElNinoNews{}, &models.SurveyParticipant{}, &models.SurveyEvent{}, &models.SurveyTemplate{}, &models.SurveyAccess{}); err != nil {
		log.Println("Database AutoMigrate error:", err)
	}
}
