package repository

import (
	entity "github.com/rizalnurochman/User/Models"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateAkun(user entity.User) (entity.User, error)
	FindUserByEmail(email string) (entity.User, error)
}

type userRepository struct {
	db *gorm.DB	
}

//Fungsi untuk memuat instance baru dari userRepository
func NewUserRepository(db *gorm.DB) *userRepository  {
	return &userRepository{db}
}

//Implementasi Interface
//Create Akun
func (r *userRepository) CreateAkun(user entity.User) (entity.User, error) {
	err:=r.db.Create(&user).Error
	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *userRepository) FindUserByEmail(email string) (entity.User, error)  {
	var daftarUser entity.User
	err := r.db.Where("email = ?", email).First(&daftarUser).Error
	if err != nil {
		return daftarUser, err
	}

	return daftarUser, nil
}