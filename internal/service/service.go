package service

import "auth_service/internal/repository"

type AuthService struct {
	userRepository *repository.UserRepository
	jwt            []byte
}

func NewAuthService(userRepository *repository.UserRepository, jwt string) *AuthService {
	return &AuthService{userRepository: userRepository, jwt: []byte(jwt)}
}

func (s *AuthService) Register() {

}

func (s *AuthService) Login(username string, password string) (string, error) {}
