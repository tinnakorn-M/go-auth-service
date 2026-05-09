package profile

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-auth-service/internal/domain"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/apperror"
	"go-auth-service/internal/shared/cache"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type Payload struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"fullName"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatarUrl"`
	CreatedAt time.Time `json:"createdAt"`
}

type Service struct {
	users     repository.UserRepository
	cache     cache.Cache
	uploadDir string
	baseURL   string
}

func NewService(users repository.UserRepository, cache cache.Cache, uploadDir string, baseURL string) *Service {
	return &Service{users: users, cache: cache, uploadDir: uploadDir, baseURL: strings.TrimRight(baseURL, "/")}
}

func (s *Service) Get(ctx context.Context, userID string) (*Payload, error) {
	cacheKey := "profile:" + userID
	var cached Payload
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.NotFound("user")
		}

		return nil, apperror.Internal("failed to load profile", err)
	}

	payload := toPayload(user)
	_ = s.cache.Set(ctx, cacheKey, payload, 5*time.Minute)
	return &payload, nil
}

func (s *Service) Update(ctx context.Context, userID string, fullName string, bio string) (*Payload, error) {
	user, err := s.users.UpdateProfile(ctx, userID, strings.TrimSpace(fullName), strings.TrimSpace(bio))
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, apperror.NotFound("user")
		}

		return nil, apperror.Internal("failed to update profile", err)
	}

	payload := toPayload(user)
	_ = s.cache.Set(ctx, "profile:"+userID, payload, 5*time.Minute)
	return &payload, nil
}

func (s *Service) UploadAvatar(ctx context.Context, userID string, fileHeader *multipart.FileHeader) (*Payload, error) {
	if fileHeader.Size > 5<<20 {
		return nil, apperror.BadRequest("file_too_large", "avatar must be 5MB or smaller", nil)
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, apperror.BadRequest("invalid_file", "failed to open uploaded file", err)
	}
	defer file.Close()

	buffer := make([]byte, 512)
	readBytes, err := file.Read(buffer)
	if err != nil {
		return nil, apperror.BadRequest("invalid_file", "failed to read uploaded file", err)
	}

	contentType := http.DetectContentType(buffer[:readBytes])
	extension := extensionFromContentType(contentType)
	if extension == "" {
		return nil, apperror.BadRequest("unsupported_file", "avatar must be PNG, JPEG, or WebP", nil)
	}

	if _, err := file.Seek(0, 0); err != nil {
		return nil, apperror.BadRequest("invalid_file", "failed to reset uploaded file", err)
	}

	avatarDir := filepath.Join(s.uploadDir, "avatars")
	if err := os.MkdirAll(avatarDir, 0o755); err != nil {
		return nil, apperror.Internal("failed to prepare upload directory", err)
	}

	fileID, err := gonanoid.New(21)
	if err != nil {
		return nil, apperror.Internal("failed to generate avatar filename", err)
	}

	fileName := fileID + extension
	destinationPath := filepath.Join(avatarDir, fileName)
	if err := saveMultipartFile(fileHeader, destinationPath); err != nil {
		return nil, apperror.Internal("failed to save avatar", err)
	}

	avatarURL := fmt.Sprintf("%s/uploads/avatars/%s", s.baseURL, fileName)
	user, err := s.users.UpdateAvatar(ctx, userID, avatarURL)
	if err != nil {
		return nil, apperror.Internal("failed to update avatar", err)
	}

	payload := toPayload(user)
	_ = s.cache.Set(ctx, "profile:"+userID, payload, 5*time.Minute)
	return &payload, nil
}

func extensionFromContentType(contentType string) string {
	switch contentType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	default:
		return ""
	}
}

func saveMultipartFile(fileHeader *multipart.FileHeader, destinationPath string) error {
	source, err := fileHeader.Open()
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(destinationPath)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = destination.ReadFrom(source)
	return err
}

func toPayload(user *domain.User) Payload {
	return Payload{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Bio:       user.Bio,
		AvatarURL: user.AvatarURL,
		CreatedAt: user.CreatedAt,
	}
}
