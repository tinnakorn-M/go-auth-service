package auth

import (
	"context"
	"strings"
	"time"

	"go-auth-service/internal/domain"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/apperror"
	"go-auth-service/internal/shared/authn"
	"go-auth-service/pkg/hash"

	"gorm.io/gorm"
)

type TokenMeta struct {
	IPAddress string
	UserAgent string
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

type LoginInput struct {
	Email    string
	Password string
}

type UserPayload struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"fullName"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatarUrl"`
	CreatedAt time.Time `json:"createdAt"`
}

type AuthPayload struct {
	User   UserPayload      `json:"user"`
	Tokens *authn.TokenPair `json:"tokens"`
}

type Service struct {
	users         repository.UserRepository
	refreshTokens repository.RefreshTokenRepository
	tokenManager  *authn.TokenManager
}

func NewService(users repository.UserRepository, refreshTokens repository.RefreshTokenRepository, tokenManager *authn.TokenManager) *Service {
	return &Service{users: users, refreshTokens: refreshTokens, tokenManager: tokenManager}
}

func (s *Service) Register(ctx context.Context, input RegisterInput, meta TokenMeta) (*AuthPayload, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(input.Email))
	_, err := s.users.GetByEmail(ctx, normalizedEmail)
	if err == nil {
		return nil, apperror.Conflict("email is already registered", nil)
	}

	if err != nil && !repository.IsNotFound(err) {
		return nil, apperror.Internal("failed to check existing account", err)
	}

	hashedPassword, err := hash.HashPassword(input.Password)
	if err != nil {
		return nil, apperror.Internal("failed to hash password", err)
	}

	user := &domain.User{
		Email:        normalizedEmail,
		PasswordHash: hashedPassword,
		FullName:     strings.TrimSpace(input.FullName),
	}

	if err := s.users.Create(ctx, user); err != nil {
		if repository.IsUniqueViolation(err) {
			return nil, apperror.Conflict("email is already registered", err)
		}

		return nil, apperror.Internal("failed to create user", err)
	}

	return s.issueTokens(ctx, user, meta)
}

func (s *Service) Login(ctx context.Context, input LoginInput, meta TokenMeta) (*AuthPayload, error) {
	user, err := s.users.GetByEmail(ctx, input.Email)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.Unauthorized("invalid credentials")
		}

		return nil, apperror.Internal("failed to load user", err)
	}

	if !hash.CheckPassword(input.Password, user.PasswordHash) {
		return nil, apperror.Unauthorized("invalid credentials")
	}

	return s.issueTokens(ctx, user, meta)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string, meta TokenMeta) (*AuthPayload, error) {
	claims, err := s.tokenManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	storedToken, err := s.refreshTokens.GetByTokenHash(ctx, authn.HashToken(refreshToken))
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.Unauthorized("refresh token is invalid or expired")
		}

		return nil, apperror.Internal("failed to load refresh token", err)
	}

	if storedToken.RevokedAt != nil || time.Now().After(storedToken.ExpiresAt) || storedToken.UserID != claims.UserID {
		return nil, apperror.Unauthorized("refresh token is invalid or expired")
	}

	user, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.Unauthorized("account no longer exists")
		}

		return nil, apperror.Internal("failed to load user", err)
	}

	if err := s.refreshTokens.RevokeByTokenHash(ctx, storedToken.TokenHash); err != nil && err != gorm.ErrRecordNotFound {
		return nil, apperror.Internal("failed to rotate refresh token", err)
	}

	return s.issueTokens(ctx, user, meta)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if _, err := s.tokenManager.ParseRefreshToken(refreshToken); err != nil {
		return err
	}

	if err := s.refreshTokens.RevokeByTokenHash(ctx, authn.HashToken(refreshToken)); err != nil {
		if repository.IsNotFound(err) {
			return nil
		}

		return apperror.Internal("failed to revoke refresh token", err)
	}

	return nil
}

func (s *Service) issueTokens(ctx context.Context, user *domain.User, meta TokenMeta) (*AuthPayload, error) {
	tokens, err := s.tokenManager.GenerateTokenPair(user)
	if err != nil {
		return nil, apperror.Internal("failed to generate tokens", err)
	}

	if err := s.refreshTokens.Create(ctx, &domain.RefreshToken{
		UserID:    user.ID,
		TokenHash: authn.HashToken(tokens.RefreshToken),
		UserAgent: meta.UserAgent,
		IPAddress: meta.IPAddress,
		ExpiresAt: tokens.RefreshTokenExpiresAt,
	}); err != nil {
		return nil, apperror.Internal("failed to persist refresh token", err)
	}

	return &AuthPayload{User: toUserPayload(user), Tokens: tokens}, nil
}

func toUserPayload(user *domain.User) UserPayload {
	return UserPayload{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Bio:       user.Bio,
		AvatarURL: user.AvatarURL,
		CreatedAt: user.CreatedAt,
	}
}
