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
    userRepo       *repository.UserRepository
    refreshTokenRepo *repository.RefreshTokenRepository
    config         *config.Config
}

func NewAuthService(userRepo *repository.UserRepository, refreshTokenRepo *repository.RefreshTokenRepository, cfg *config.Config) *AuthService {
    return &AuthService{
        userRepo:       userRepo,
        refreshTokenRepo: refreshTokenRepo,
        config:         cfg,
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


func (s *AuthService) Login(loginReq *models.UserLogin) (*models.LoginResponse, error) {
    user, err := s.userRepo.GetUserByEmail(loginReq.Email)
    if err != nil {
        return nil, errors.New("invalid credentials")
    }

    if !utils.CheckPasswordHash(loginReq.Password, user.PasswordHash) {
        return nil, errors.New("invalid credentials")
    }

    // Generate access token
    accessToken, err := utils.GenerateJWT(
        s.config.JWTSecret,
        user.ID,
        user.Role,
        time.Hour, // Access token expires in 1 hour
    )
    if err != nil {
        return nil, err
    }

    // Generate refresh token
    refreshToken, err := utils.GenerateRefreshToken()
    if err != nil {
        return nil, err
    }

    // Store refresh token in database
    refreshTokenExpiry := time.Now().Add(24 * time.Hour * 7) // 7 days
    err = s.refreshTokenRepo.Create(&models.RefreshToken{
        UserID:    user.ID,
        Token:     refreshToken,
        ExpiresAt: refreshTokenExpiry,
    })
    if err != nil {
        return nil, err
    }

    return &models.LoginResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ID:          user.ID,
        Username:    user.Username,
        Email:       user.Email,
        Role:        user.Role,
        CreatedAt:   user.CreatedAt,
    }, nil
}

func (s *AuthService) RefreshToken(refreshToken string) (*models.LoginResponse, error) {
    // Verify refresh token exists and isn't expired
    token, err := s.refreshTokenRepo.GetByToken(refreshToken)
    if err != nil {
        return nil, errors.New("invalid refresh token")
    }

    if time.Now().After(token.ExpiresAt) {
        return nil, errors.New("refresh token expired")
    }

    // Get user data
    user, err := s.userRepo.GetUserByID(token.UserID)
    if err != nil {
        return nil, errors.New("user not found")
    }

    // Generate new access token
    newAccessToken, err := utils.GenerateJWT(
        s.config.JWTSecret,
        user.ID,
        user.Role,
        time.Hour, // New access token expires in 1 hour
    )
    if err != nil {
        return nil, err
    }

    // Generate new refresh token (optional: rotate refresh token)
    newRefreshToken, err := utils.GenerateRefreshToken()
    if err != nil {
        return nil, err
    }

    // Store new refresh token and delete old one
    newRefreshTokenExpiry := time.Now().Add(24 * time.Hour * 7) // 7 days
    err = s.refreshTokenRepo.Create(&models.RefreshToken{
        UserID:    user.ID,
        Token:     newRefreshToken,
        ExpiresAt: newRefreshTokenExpiry,
    })
    if err != nil {
        return nil, err
    }

    // Delete old refresh token
    err = s.refreshTokenRepo.Delete(token.ID)
    if err != nil {
        return nil, err
    }

   //  userResponse := models.UserResponse{
   //      ID:        user.ID,
   //      Username:  user.Username,
   //      Email:     user.Email,
   //      Role:      user.Role,
   //      CreatedAt: user.CreatedAt,
   //  }

    return &models.LoginResponse{
        AccessToken:  newAccessToken,
        RefreshToken: newRefreshToken,
        ID:          user.ID,
        Username:    user.Username,
        Email:       user.Email,
        Role:        user.Role,
        CreatedAt:   user.CreatedAt,
    }, nil
}