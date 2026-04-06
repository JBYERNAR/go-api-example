package user

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	domainstorage "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/storage"
	domainuser "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/user"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type UseCase interface {
	Create(ctx context.Context, input CreateUser) (domainuser.User, error)
	GetByID(ctx context.Context, id int64) (domainuser.User, error)
	List(ctx context.Context, input ListUsers) ([]domainuser.User, error)
	Update(ctx context.Context, id int64, input UpdateUser) (domainuser.User, error)
	Delete(ctx context.Context, id int64) error
}

type PhotoInput struct {
	Filename    string
	ContentType string
	Data        []byte
}

type CreateUser struct {
	Email string
	Name  string
	Role  domainuser.Role
	Photo *PhotoInput
}

type UpdateUser struct {
	Email       *string
	Name        *string
	Role        *domainuser.Role
	Photo       *PhotoInput
	RemovePhoto bool
}

type ListUsers struct {
	Limit  int
	Offset int
}

type useCase struct {
	repo    domainuser.Repository
	storage domainstorage.ObjectStorage
	logger  logger.Logger
	now     func() time.Time
}

func New(repo domainuser.Repository, storage domainstorage.ObjectStorage, log logger.Logger) UseCase {
	if repo == nil {
		panic("user usecase: nil repository")
	}
	if storage == nil {
		storage = noopStorage{}
	}
	if log == nil {
		log = logger.Nop{}
	}

	return &useCase{
		repo:    repo,
		storage: storage,
		logger:  log,
		now:     time.Now,
	}
}

func (uc *useCase) Create(ctx context.Context, input CreateUser) (domainuser.User, error) {
	now := uc.now().UTC()
	user := domainuser.User{
		Email:     strings.TrimSpace(strings.ToLower(input.Email)),
		Name:      strings.TrimSpace(input.Name),
		Role:      normalizeRole(input.Role),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := user.Validate(); err != nil {
		return domainuser.User{}, err
	}

	created, err := uc.repo.Create(ctx, user)
	if err != nil {
		return domainuser.User{}, fmt.Errorf("create user: %w", err)
	}

	if input.Photo == nil || len(input.Photo.Data) == 0 {
		return created, nil
	}

	location, err := uc.storage.Save(ctx, photoKey(created.ID, input.Photo.Filename, now), input.Photo.Data, input.Photo.ContentType)
	if err != nil {
		_ = uc.repo.Delete(ctx, created.ID)
		return domainuser.User{}, fmt.Errorf("save user photo: %w", err)
	}

	created.Photo = location
	created.UpdatedAt = uc.now().UTC()

	updated, err := uc.repo.Update(ctx, created)
	if err != nil {
		_ = uc.storage.Delete(ctx, location)
		return domainuser.User{}, fmt.Errorf("update user with photo: %w", err)
	}

	return updated, nil
}

func (uc *useCase) GetByID(ctx context.Context, id int64) (domainuser.User, error) {
	if id <= 0 {
		return domainuser.User{}, fmt.Errorf("%w: user id must be positive", domainuser.ErrInvalidData)
	}

	user, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return domainuser.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (uc *useCase) List(ctx context.Context, input ListUsers) ([]domainuser.User, error) {
	if input.Offset < 0 {
		return nil, fmt.Errorf("%w: offset must be non-negative", domainuser.ErrInvalidData)
	}

	users, err := uc.repo.List(ctx, domainuser.Filter{
		Limit:  normalizeLimit(input.Limit),
		Offset: input.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}

func (uc *useCase) Update(ctx context.Context, id int64, input UpdateUser) (domainuser.User, error) {
	if id <= 0 {
		return domainuser.User{}, fmt.Errorf("%w: user id must be positive", domainuser.ErrInvalidData)
	}

	current, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return domainuser.User{}, fmt.Errorf("get user for update: %w", err)
	}

	updated := current
	if input.Email != nil {
		updated.Email = strings.TrimSpace(strings.ToLower(*input.Email))
	}
	if input.Name != nil {
		updated.Name = strings.TrimSpace(*input.Name)
	}
	if input.Role != nil {
		updated.Role = normalizeRole(*input.Role)
	}
	updated.UpdatedAt = uc.now().UTC()

	if input.RemovePhoto && input.Photo == nil {
		updated.Photo = ""
	}

	var newLocation string
	if input.Photo != nil && len(input.Photo.Data) > 0 {
		newLocation, err = uc.storage.Save(ctx, photoKey(updated.ID, input.Photo.Filename, updated.UpdatedAt), input.Photo.Data, input.Photo.ContentType)
		if err != nil {
			return domainuser.User{}, fmt.Errorf("save user photo: %w", err)
		}
		updated.Photo = newLocation
	}

	if err := updated.Validate(); err != nil {
		if newLocation != "" {
			_ = uc.storage.Delete(ctx, newLocation)
		}
		return domainuser.User{}, err
	}

	saved, err := uc.repo.Update(ctx, updated)
	if err != nil {
		if newLocation != "" {
			_ = uc.storage.Delete(ctx, newLocation)
		}
		return domainuser.User{}, fmt.Errorf("update user: %w", err)
	}

	if current.Photo != "" && current.Photo != saved.Photo {
		if err := uc.storage.Delete(ctx, current.Photo); err != nil {
			uc.logger.Warn("delete previous user photo failed", "user_id", saved.ID, "err", err)
		}
	}

	return saved, nil
}

func (uc *useCase) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: user id must be positive", domainuser.ErrInvalidData)
	}

	current, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get user for delete: %w", err)
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	if current.Photo != "" {
		if err := uc.storage.Delete(ctx, current.Photo); err != nil {
			uc.logger.Warn("delete user photo failed", "user_id", id, "err", err)
		}
	}

	return nil
}

func normalizeLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultListLimit
	case limit > maxListLimit:
		return maxListLimit
	default:
		return limit
	}
}

func normalizeRole(role domainuser.Role) domainuser.Role {
	if role == "" {
		return domainuser.RoleUser
	}
	return role
}

func photoKey(userID int64, filename string, now time.Time) string {
	ext := strings.ToLower(filepath.Ext(filename))
	base := sanitize(strings.TrimSuffix(filepath.Base(filename), ext))
	if base == "" {
		base = "photo"
	}
	if ext == "" {
		ext = ".bin"
	}
	return fmt.Sprintf("users/%d/%d_%s%s", userID, now.UnixNano(), base, ext)
}

func sanitize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return ""
	}

	builder := strings.Builder{}
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '-' || char == '_':
			builder.WriteRune(char)
		default:
			builder.WriteRune('-')
		}
	}

	return strings.Trim(builder.String(), "-")
}

type noopStorage struct{}

func (noopStorage) Save(_ context.Context, key string, _ []byte, _ string) (string, error) {
	return key, nil
}

func (noopStorage) Delete(context.Context, string) error {
	return nil
}
