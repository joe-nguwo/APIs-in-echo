package db

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


var DB *gorm.DB

func DbConnect(){
	err := godotenv.Load()
	if err != nil{
		log.Fatal("Error occured failed to load .env file")

	}

	port := os.Getenv("DB_PORT")
	pwd := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")

	dsn := fmt.Sprintf(
    "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
    dbHost,
    user,
    pwd,
    dbName,
    port,
)
	DB,err = gorm.Open(postgres.Open(dsn),&gorm.Config{})
	if err != nil{
		log.Fatal("error failed to connect to the databsase ",err)
	}
	log.Println("connection succefully")
	
}


