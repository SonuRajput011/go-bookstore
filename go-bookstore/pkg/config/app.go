package config

import (
	"log"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	db *gorm.DB
)

func Connect() {
	d, err := gorm.Open("mysql", "user:Password@123@tcp(localhost:3306)/bookstore?parseTime=true&loc=Local")
	if err != nil {
		log.Fatal("DB open error:", err)
	}
	log.Println("✅ MySQL connected successfully")
	db = d
}

func GetDB() *gorm.DB {
	if db == nil {
		Connect()
	}
	return db
}
