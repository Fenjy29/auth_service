package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"auth_service/internal/dto"
	"auth_service/internal/model"
	"auth_service/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepository *repository.UserRepository
	jwt            []byte
}

func NewAuthService(userRepository *repository.UserRepository, jwt string) *AuthService {
	return &AuthService{userRepository: userRepository, jwt: []byte(jwt)}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (string, string, *dto.UserResponse, error) {
	if req.Email == "" || req.Password == "" || req.Name == "" {
		return "", "", nil, errors.New("email, password, and name are required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", "", nil, err
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	createdUser, err := s.userRepository.CreateUser(ctx, user)
	if err != nil {
		return "", "", nil, err
	}

	accessToken, err := s.generateAccessToken(createdUser)
	if err != nil {
		return "", "", nil, err
	}

	refreshToken, err := s.issueRefreshToken(ctx, createdUser.ID)
	if err != nil {
		return "", "", nil, err
	}

	return accessToken, refreshToken, dto.NewUserResponse(createdUser), nil
}

func (s *AuthService) Login(ctx context.Context, email string, password string) (string, string, *dto.UserResponse, error) {
	if email == "" || password == "" {
		return "", "", nil, errors.New("email and password are required")
	}

	user, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return "", "", nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", nil, errors.New("invalid credentials")
	}

	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", nil, err
	}

	refreshToken, err := s.issueRefreshToken(ctx, user.ID)
	if err != nil {
		return "", "", nil, err
	}

	return accessToken, refreshToken, dto.NewUserResponse(user), nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, string, *dto.UserResponse, error) {
	if refreshToken == "" {
		return "", "", nil, errors.New("refresh token is required")
	}

	stored, err := s.userRepository.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", nil, err
	}

	if time.Now().After(stored.ExpiresAt) {
		_ = s.userRepository.DeleteRefreshToken(ctx, refreshToken)
		return "", "", nil, errors.New("refresh token expired")
	}

	user, err := s.userRepository.GetByID(ctx, stored.UserID)
	if err != nil {
		return "", "", nil, err
	}

	_ = s.userRepository.DeleteRefreshToken(ctx, refreshToken)

	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", nil, err
	}

	newRefreshToken, err := s.issueRefreshToken(ctx, user.ID)
	if err != nil {
		return "", "", nil, err
	}

	return accessToken, newRefreshToken, dto.NewUserResponse(user), nil
}

func (s *AuthService) VerifyAccessToken(tokenString string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwt, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func (s *AuthService) generateAccessToken(user *model.User) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(user.ID),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   claims.Subject,
		"iat":   claims.IssuedAt.Unix(),
		"exp":   claims.ExpiresAt.Unix(),
		"email": user.Email,
		"name":  user.Name,
	})

	return token.SignedString(s.jwt)
}

func (s *AuthService) issueRefreshToken(ctx context.Context, userID int) (string, error) {
	refreshToken, err := generateRandomToken(32)
	if err != nil {
		return "", err
	}

	rt := &model.RefreshToken{
		UserID:    userID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}

	if err := s.userRepository.SaveRefreshToken(ctx, rt); err != nil {
		return "", err
	}

	return refreshToken, nil
}

func generateRandomToken(size int) (string, error) {
	b := make([]byte, size)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}
