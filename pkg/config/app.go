package config

import (
	"os"
	"github.com/joho/godotenv"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	db  *gorm.DB
)

func Connect(){
	godotenv.Load(".env")
	dbURL := os.Getenv("DB_URL")
	d, err := gorm.Open("mysql", dbURL)
	if err != nil {
		panic("Failed to connect to database!")
	}
	db = d
}

func GetDB() *gorm.DB{
	return db
}
