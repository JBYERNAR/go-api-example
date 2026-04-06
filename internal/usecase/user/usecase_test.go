package user

import (
	"context"
	"errors"
	"testing"
	"time"

	domainuser "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/user"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

func TestCreateUserStoresPhotoAndPersistsLocation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 16, 0, 0, 0, time.UTC)
	repo := &mockRepository{
		createFn: func(_ context.Context, user domainuser.User) (domainuser.User, error) {
			user.ID = 7
			return user, nil
		},
		updateFn: func(_ context.Context, user domainuser.User) (domainuser.User, error) {
			return user, nil
		},
	}
	storage := &mockStorage{
		saveFn: func(_ context.Context, key string, data []byte, contentType string) (string, error) {
			if key == "" || len(data) == 0 || contentType != "image/png" {
				t.Fatalf("Save() received unexpected payload key=%q contentType=%q len=%d", key, contentType, len(data))
			}
			return "users/7/photo.png", nil
		},
	}

	uc := New(repo, storage, logger.Nop{}).(*useCase)
	uc.now = func() time.Time { return now }

	user, err := uc.Create(context.Background(), CreateUser{
		Email: "john@example.com",
		Name:  "John",
		Role:  domainuser.RoleUser,
		Photo: &PhotoInput{
			Filename:    "photo.png",
			ContentType: "image/png",
			Data:        []byte("png-bytes"),
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if user.ID != 7 {
		t.Fatalf("Create() ID = %d, want 7", user.ID)
	}
	if user.Photo != "users/7/photo.png" {
		t.Fatalf("Create() photo = %q, want %q", user.Photo, "users/7/photo.png")
	}
}

func TestUpdateUserReplacesPreviousPhoto(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 17, 0, 0, 0, time.UTC)
	repo := &mockRepository{
		getByIDFn: func(_ context.Context, id int64) (domainuser.User, error) {
			return domainuser.User{
				ID:        id,
				Email:     "john@example.com",
				Name:      "John",
				Role:      domainuser.RoleUser,
				Photo:     "users/7/old.png",
				CreatedAt: now.Add(-time.Hour),
				UpdatedAt: now.Add(-time.Hour),
			}, nil
		},
		updateFn: func(_ context.Context, user domainuser.User) (domainuser.User, error) {
			return user, nil
		},
	}
	storage := &mockStorage{
		saveFn: func(_ context.Context, _ string, _ []byte, _ string) (string, error) {
			return "users/7/new.png", nil
		},
	}

	uc := New(repo, storage, logger.Nop{}).(*useCase)
	uc.now = func() time.Time { return now }

	updated, err := uc.Update(context.Background(), 7, UpdateUser{
		Photo: &PhotoInput{
			Filename:    "new.png",
			ContentType: "image/png",
			Data:        []byte("new-bytes"),
		},
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Photo != "users/7/new.png" {
		t.Fatalf("Update() photo = %q, want %q", updated.Photo, "users/7/new.png")
	}
	if len(storage.deleted) != 1 || storage.deleted[0] != "users/7/old.png" {
		t.Fatalf("Delete() calls = %v, want old photo to be deleted", storage.deleted)
	}
}

func TestDeleteUserDeletesPhoto(t *testing.T) {
	t.Parallel()

	repo := &mockRepository{
		getByIDFn: func(_ context.Context, id int64) (domainuser.User, error) {
			return domainuser.User{ID: id, Email: "john@example.com", Name: "John", Role: domainuser.RoleUser, Photo: "users/5/photo.png"}, nil
		},
		deleteFn: func(_ context.Context, id int64) error {
			if id != 5 {
				t.Fatalf("Delete() id = %d, want 5", id)
			}
			return nil
		},
	}
	storage := &mockStorage{}

	uc := New(repo, storage, logger.Nop{})
	if err := uc.Delete(context.Background(), 5); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if len(storage.deleted) != 1 || storage.deleted[0] != "users/5/photo.png" {
		t.Fatalf("Delete() storage calls = %v, want users/5/photo.png", storage.deleted)
	}
}

type mockRepository struct {
	getByIDFn    func(ctx context.Context, id int64) (domainuser.User, error)
	getByEmailFn func(ctx context.Context, email string) (domainuser.User, error)
	listFn       func(ctx context.Context, filter domainuser.Filter) ([]domainuser.User, error)
	createFn     func(ctx context.Context, user domainuser.User) (domainuser.User, error)
	updateFn     func(ctx context.Context, user domainuser.User) (domainuser.User, error)
	deleteFn     func(ctx context.Context, id int64) error
}

func (m *mockRepository) GetByID(ctx context.Context, id int64) (domainuser.User, error) {
	if m.getByIDFn == nil {
		return domainuser.User{}, errors.New("unexpected GetByID call")
	}
	return m.getByIDFn(ctx, id)
}

func (m *mockRepository) GetByEmail(ctx context.Context, email string) (domainuser.User, error) {
	if m.getByEmailFn == nil {
		return domainuser.User{}, errors.New("unexpected GetByEmail call")
	}
	return m.getByEmailFn(ctx, email)
}

func (m *mockRepository) List(ctx context.Context, filter domainuser.Filter) ([]domainuser.User, error) {
	if m.listFn == nil {
		return nil, errors.New("unexpected List call")
	}
	return m.listFn(ctx, filter)
}

func (m *mockRepository) Create(ctx context.Context, user domainuser.User) (domainuser.User, error) {
	if m.createFn == nil {
		return domainuser.User{}, errors.New("unexpected Create call")
	}
	return m.createFn(ctx, user)
}

func (m *mockRepository) Update(ctx context.Context, user domainuser.User) (domainuser.User, error) {
	if m.updateFn == nil {
		return domainuser.User{}, errors.New("unexpected Update call")
	}
	return m.updateFn(ctx, user)
}

func (m *mockRepository) Delete(ctx context.Context, id int64) error {
	if m.deleteFn == nil {
		return errors.New("unexpected Delete call")
	}
	return m.deleteFn(ctx, id)
}

type mockStorage struct {
	saveFn  func(ctx context.Context, key string, data []byte, contentType string) (string, error)
	deleted []string
}

func (m *mockStorage) Save(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	if m.saveFn == nil {
		return "", errors.New("unexpected Save call")
	}
	return m.saveFn(ctx, key, data, contentType)
}

func (m *mockStorage) Delete(_ context.Context, location string) error {
	m.deleted = append(m.deleted, location)
	return nil
}
