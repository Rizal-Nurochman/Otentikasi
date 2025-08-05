package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	entity "github.com/rizalnurochman/User/Models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectionDatabase()  {
	err := godotenv.Load() //Memuat file .env
	if err != nil {
		log.Fatal("Gagal memuat file .env", err.Error())
	}

	db_user:=os.Getenv("DB_USER")
	db_password:=os.Getenv("DB_PASSWORD")
	db_host:=os.Getenv("DB_HOST")
	db_port:=os.Getenv("DB_PORT")
	db_name:=os.Getenv("DB_NAME")
	dsn := db_user+":"+db_password+"@tcp("+db_host+":"+db_port+")/"+db_name+"?charset=utf8mb4&parseTime=True&loc=Local"

  DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal memuat databse")
	}

	DB.AutoMigrate(&entity.User{})
}