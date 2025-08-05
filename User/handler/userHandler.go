package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	input "github.com/rizalnurochman/User/Models"
	"github.com/rizalnurochman/User/Service"
)

type userHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *userHandler  {
	return &userHandler{service}
}

//Endpoint ketika user daftar akun
func (h *userHandler) RegisterHandler(c *gin.Context) {
	var inputDataByUser input.UserRegister
	err:=c.ShouldBindJSON(&inputDataByUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message":"Field ada yang masih kosng",
			"error":err.Error(),
		})
		return
	}

	newUser, err := h.service.DaftarAkun(inputDataByUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":"Akun berhasil dibuat!",
		"ID":newUser.ID,
		"nama":newUser.Nama,
		"email":newUser.Email,
	})
}

//Endpoint ketika user login
func (h *userHandler) LoginHandler(c *gin.Context) {
	var inputDataByUser input.UserLogin
	err := c.ShouldBindJSON(&inputDataByUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Field ada yang masih kosong",
			"error":   err.Error(),
		})
		return
	}

	userFound, token, err := h.service.LoginAkun(inputDataByUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil! Selamat datang " + userFound.Nama+"!",
		"ID":     userFound.ID,
		"token": token,
	})
}