package service

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	entity "github.com/rizalnurochman/User/Models"
	input "github.com/rizalnurochman/User/Models"
	repository "github.com/rizalnurochman/User/Repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	DaftarAkun(user input.UserRegister) (entity.User, error)
	LoginAkun(user input.UserLogin) (entity.User, string, error)
}

type userService struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) *userService  {
	return &userService{repository}
}

//Implemetasi interface
//DaftarAkun
func (s *userService) DaftarAkun(user input.UserRegister) (entity.User, error)  {
	inputUser:=entity.User{
		Nama: user.Nama,
		Email: user.Email,
		//password akan di hash terlebih dahulu
	}

	_, err := s.repository.FindUserByEmail(inputUser.Email)
	if err == nil { //Jika tidak ada error berarti email udah ada
		return entity.User{}, err
	}

	//Cek apakah memang erornya karena datanya emang ngga ketemu
	if !errors.Is(err, gorm.ErrRecordNotFound) {
    return entity.User{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return inputUser, err
	}

	inputUser.Password = string(passwordHash)
	newUser, err := s.repository.CreateAkun(inputUser)
	if err != nil {
		return newUser, err
	}

	return newUser, nil
}

func (s *userService) GenerateTokenJWT(IDUser uint) (string, error)  {
	//Payload claims adalah data yang ingin kita simpan di dalam token
	claims:=jwt.MapClaims{} //Membuat wadah kosong untuk menyimpan informasi token
	claims["user_id"]=IDUser //Menyimpan ID user ke dalam token
	claims["expired"] = time.Now().Add(time.Hour*24).Unix() //Token berlaku selama 24 jam

	//Membuat token dengan metode HS256 dan claims di atas
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	//Menandatangani token dengan secret key dari .env dan mengubahnya menjadi string
	signedToken, err := token.SignedString([]byte(os.Getenv("SECRET_KEY")))
	if err != nil {
		return signedToken, err
	}

	return signedToken, nil
}

func (s *userService) LoginAkun(user input.UserLogin) (entity.User, string, error)  {
	email:=user.Email
	//Find user by email dulu
	userFound, err := s.repository.FindUserByEmail(email)
	if err != nil {
		return userFound, "", err
	}

	//Membandingkan password dari database dan input dari user yang telah dihash
	password:=user.Password
	err = bcrypt.CompareHashAndPassword([]byte(userFound.Password), []byte(password))
	if err != nil {
		return userFound, "", err
	}

	//Jika password cocok, generate tokennya
	token, err := s.GenerateTokenJWT(uint(userFound.ID))
	if err != nil {
		return userFound, "", err
	}

	return userFound, token, err
}