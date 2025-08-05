package models

type UserRegister struct {
	Nama			string `json:"nama" binding:"required" default:"Sam Altman"`
	Email			string `json:"email" binding:"required,email" default:"samaltman123@gmail.com"`
	Password	string `json:"password" binding:"required"`
}

type UserLogin struct {
	Email			string `json:"email" binding:"required,email" default:"samaltman123@gmail.com"`
	Password	string `json:"password" binding:"required"`
}