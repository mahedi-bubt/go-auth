package service

import (
	"errors"
	"time"
	"go-auth/config"
	"go-auth/models"
	"go-auth/repository"
	"go-auth/utils"
)

type AuthService struct {
	userRepo *repository.UserRepository
	config   *config.Config
}

func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		config:   cfg,
	}
}

func (s *AuthService) Register(userReq *models.UserRegister) (*models.UserResponse, error) {
	// Check if user already exists
	_, err := s.userRepo.GetUserByEmail(userReq.Email)
	if err == nil {
		return nil, errors.New("email already in use")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(userReq.Password, s.config.BcryptCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Username:     userReq.Username,
		Email:        userReq.Email,
		PasswordHash: hashedPassword,
		Role:         "user", // default role
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *AuthService) Login(loginReq *models.UserLogin) (string, error) {
	user, err := s.userRepo.GetUserByEmail(loginReq.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// Compare password
	if !utils.CheckPasswordHash(loginReq.Password, user.PasswordHash) {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(
		s.config.JWTSecret,
		user.ID,
		user.Role,
		time.Hour*24,
	)
	if err != nil {
		return "", err
	}

	return token, nil
}