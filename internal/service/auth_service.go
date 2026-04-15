package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"go-auth-service/internal/models"
	"go-auth-service/pkg/hash"
	"go-auth-service/pkg/token"
	"time"

	"gorm.io/gorm"
)

type AuthService struct {
	DB        *gorm.DB
	JWTSecret string
}

func NewAuthService(db *gorm.DB, secret string) *AuthService {
	return &AuthService{DB: db, JWTSecret: secret}
}

func generateRefreshToken() string {

	b := make([]byte, 32)
	rand.Read(b)

	return hex.EncodeToString(b)
}

func (s *AuthService) Register(email string, password string) (*models.User, error) {

	hashed, err := hash.HashPassword(password)

	if err != nil {
		return nil, err
	}

	user := models.User{
		Email:    email,
		Password: hashed,
	}

	err = s.DB.Create(&user).Error

	return &user, err
}

func (s *AuthService) Login(email string, password string) (string, string, string, error) {

	var user models.User

	err := s.DB.Where("email = ?", email).First(&user).Error

	if err != nil {
		return "", "", "", errors.New("invalid credentials")
	}

	if !hash.CheckPassword(password, user.Password) {
		return "", "", "", errors.New("invalid credentials")
	}

	accessToken, err := token.GenerateAccessToken(user.ID, s.JWTSecret)

	if err != nil {
		return "", "", "", err
	}

	refreshToken := generateRefreshToken()

	rt := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(time.Hour * 24 * 7),
	}

	s.DB.Create(&rt)

	return user.ID, accessToken, refreshToken, nil
}

func (s *AuthService) Logout(refreshToken string) error {

	return s.DB.Where("token = ?", refreshToken).Delete(&models.RefreshToken{}).Error
}
