package services

import (
	"arena-sports/internal/models"
	"arena-sports/internal/repository"
	"arena-sports/internal/utils"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(req models.UserRegister) error
	Login(req models.UserLogin) (string, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo}
}

func (s *authService) Register(req models.UserRegister) error {
	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	return s.userRepo.CreateUser(&user)
}

func (s *authService) Login(req models.UserLogin) (string, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateJWT(user.ID, user.Role)
	if err != nil {
		return "", err
	}

	return token, nil
}
