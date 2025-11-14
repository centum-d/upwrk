package service

import (
	"context"
	"github.com/go-chi/jwtauth/v5"
	"golang.org/x/crypto/bcrypt"
	"time"
	"upwrk/internal/auth"
	"upwrk/internal/user"
	"upwrk/internal/user/entity"
	"upwrk/pkg/logger"
)

type AuthService struct {
	l         logger.Interface
	ur        user.UserRepository
	TokenAuth *jwtauth.JWTAuth
}

func NewAuthService(l logger.Interface, ur user.UserRepository) *AuthService {
	return &AuthService{
		l:         l,
		ur:        ur,
		TokenAuth: jwtauth.New("HS256", []byte("secret"), nil),
	}
}

func (s *AuthService) Register(ctx context.Context, username, password string) error {
	model, err := s.ur.GetByUsername(ctx, username)

	if model != nil {
		return auth.ErrUserAlreadyTaken
	}

	u := entity.User{
		Username: username,
		Password: password,
	}

	passwd, err := s.HashPassword(u.Password)
	if err != nil {
		return err
	}

	u.Password = passwd

	err = s.ur.Create(ctx, &u)
	if err != nil {
		return err
	}

	return nil
}

func (s *AuthService) Login(ctx context.Context, username, password string) (string, string, error) {
	u, err := s.ur.GetByUsername(ctx, username)
	if err != nil {
		return "", "", err
	}

	err = s.CheckPassword(u.Password, password)
	if err != nil {
		return "", "", auth.ErrWrongUsernameOrPassword
	}

	accessTokenClaims := map[string]interface{}{
		"uid":      u.ID,
		"username": u.Username,
		"exp":      time.Now().Add(time.Hour * 72).Unix(),
	}

	_, accessToken, err := s.TokenAuth.Encode(accessTokenClaims)
	if err != nil {
		return "", "", err
	}

	claims := map[string]interface{}{
		"uid": u.ID,
		//"username": u.Username,
		"exp": time.Now().Add(time.Hour * 720).Unix(),
	}

	_, refreshToken, err := s.TokenAuth.Encode(claims)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func (s *AuthService) CheckPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
