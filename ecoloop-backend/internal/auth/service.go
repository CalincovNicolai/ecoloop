package auth

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidEmail       = errors.New("email is required")
	ErrInvalidOrgName     = errors.New("organization name is required")
	ErrInvalidOrgType     = errors.New("organization type is invalid")
)

type Service struct {
	repo       UserRepository
	jwtManager *JWTManager
}

func NewService(repo UserRepository, jwtManager *JWTManager) *Service {
	return &Service{repo: repo, jwtManager: jwtManager}
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (User, error) {
	email := NormalizeEmail(input.Email)
	if email == "" || !strings.Contains(email, "@") {
		return User{}, ErrInvalidEmail
	}
	if len(input.Password) < 8 {
		return User{}, ErrWeakPassword
	}
	orgName := strings.TrimSpace(input.OrganizationName)
	if orgName == "" {
		return User{}, ErrInvalidOrgName
	}
	if !IsValidOrganizationType(input.OrganizationType) {
		return User{}, ErrInvalidOrgType
	}

	hash, err := HashPassword(input.Password)
	if err != nil {
		return User{}, err
	}

	user := User{
		Email:            email,
		PasswordHash:     hash,
		OrganizationName: orgName,
		OrganizationType: input.OrganizationType,
		Role:             RoleOrgAdmin,
		CreatedAt:        time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return User{}, err
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (string, error) {
	email := NormalizeEmail(input.Email)
	if email == "" || input.Password == "" {
		return "", ErrInvalidCredentials
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if !VerifyPassword(input.Password, user.PasswordHash) {
		return "", ErrInvalidCredentials
	}

	token, err := s.jwtManager.GenerateToken(user)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) ParseToken(token string) (Claims, error) {
	return s.jwtManager.ParseToken(token)
}
