package models

type User struct {
	ID					uint			`gorm:"primary key"`
	Nama				string
	Email				string		`gorm:"unique"`
	Password 		string
}