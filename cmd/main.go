package main

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	database "github.com/rizalnurochman/Database"
	repository "github.com/rizalnurochman/User/Repository"
	service "github.com/rizalnurochman/User/Service"
	"github.com/rizalnurochman/User/handler"
)

func main() {
	//koneksi ke database
	database.ConnectionDatabase()
	DB:=database.DB

	//Domain User
	userRepository := repository.NewUserRepository(DB)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	router:=gin.Default()
	// Gunakan middleware CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://127.0.0.1:5500", "http://localhost:5500"} // Ganti dengan origin frontend Anda
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(config))
	
	api:=router.Group("/api/v1")

	api.POST("/register", userHandler.RegisterHandler)
	api.POST("/login", userHandler.LoginHandler)

	router.Run(":"+os.Getenv("PORT_ROUTER"))
}