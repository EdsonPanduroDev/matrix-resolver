package services

import (
	"errors"
	"net/mail"
	"strings"
	"technical-challenge/go-api/models"
	"technical-challenge/go-api/repositories"

	"golang.org/x/crypto/bcrypt"
)

var (
    ErrInvalidUserData = errors.New("datos de registro inválidos")
    ErrInvalidCredentials = errors.New("credenciales incorrectas")
)

type AuthService struct{
	userRepository *repositories.UserRepository
	refreshTokenRepository *repositories.RefreshTokenRepository
	jwtSecret string
}

func NewAuthService(userRepository *repositories.UserRepository, refreshTokenRepository *repositories.RefreshTokenRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepository: userRepository,
		refreshTokenRepository: refreshTokenRepository,
		jwtSecret: jwtSecret,
	}
}

func (service *AuthService) Register(request models.RegisterRequest) (models.User, error) {
	name := strings.TrimSpace(request.Name)
	email := strings.ToLower(strings.TrimSpace(request.Email))

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email{
		return models.User{}, ErrInvalidUserData
	}

	if name == "" || len(name) > 100 {
		return models.User{}, ErrInvalidUserData
	}

	if len(request.Password) < 8 || len(request.Password) > 20{
		return models.User{}, ErrInvalidUserData
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Name: name,
		Email: email,
	}

	return service.userRepository.CreateUser(user, string(passwordHash))
}