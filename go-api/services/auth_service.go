package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"technical-challenge/go-api/models"
	"technical-challenge/go-api/repositories"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
    ErrInvalidUserData = errors.New("Datos de registro inválidos")
    ErrInvalidCredentials = errors.New("Credenciales incorrectas")
)

const (
    accessTokenDuration  = 15 * time.Minute
    refreshTokenDuration = 7 * 24 * time.Hour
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

func (service *AuthService) Login(request models.LoginRequest) (models.LoginResponse, error){
	email := strings.ToLower(strings.TrimSpace(request.Email))

	user, err := service.userRepository.FindByEmailWithPwd(email)
	if err != nil{
		return models.LoginResponse{}, err
	}

	if user.ID == 0{
		return models.LoginResponse{}, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(request.Password),
	)
	if err != nil {
		return models.LoginResponse{}, ErrInvalidCredentials
	}

	accessToken, err := service.generateToken(user.ID)
    if err != nil {
        return models.LoginResponse{}, err
    }
	refreshToken, tokenHash, err := generateRefreshToken()
    if err != nil {
        return models.LoginResponse{}, err
    }

	refreshExpiration := time.Now().Add(refreshTokenDuration)

	err = service.refreshTokenRepository.CreateRefreshToken(
		user.ID,
		tokenHash,
		refreshExpiration,
	)
	if err != nil {
        return models.LoginResponse{}, err
    }

	user.PasswordHash = ""

	return models.LoginResponse{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
		TokenType: "Bearer",
		ExpiresIn: int64(accessTokenDuration.Seconds()),
		User: user,
	}, nil

}

func (service *AuthService) Logout(refreshToken string) error {
	if refreshToken == "" {
        return repositories.ErrInvalidRefreshToken
    }

	tokenHashBytes := sha256.Sum256([]byte(refreshToken))
    tokenHash := hex.EncodeToString(tokenHashBytes[:])

	return service.refreshTokenRepository.Revoke(tokenHash)
}


func (service *AuthService) generateToken(userID int64)(string, error){
	now := time.Now()
	
	claims := jwt.RegisteredClaims{
		Subject:   fmt.Sprint(userID),
		IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate((now.Add(accessTokenDuration))),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(service.jwtSecret))
}
func generateRefreshToken() (string, string, error) {
	randomToken := make([]byte, 32)
	if _, err := rand.Read(randomToken); err != nil {
        return "", "", err
    }

	refreshToken := hex.EncodeToString(randomToken)

	tokenHashBytes := sha256.Sum256([]byte(refreshToken))
    tokenHash := hex.EncodeToString(tokenHashBytes[:])

	return refreshToken, tokenHash, nil

}