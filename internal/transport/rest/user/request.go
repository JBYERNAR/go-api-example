package userhttp

import (
	"encoding/base64"
	"fmt"

	domainuser "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/user"
	useruc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/user"
)

type CreateRequest struct {
	Email string          `json:"email"`
	Name  string          `json:"name"`
	Role  domainuser.Role `json:"role"`
	Photo *PhotoPayload   `json:"photo"`
}

func (r CreateRequest) toDTO() (useruc.CreateUser, error) {
	photo, err := r.Photo.toInput()
	if err != nil {
		return useruc.CreateUser{}, err
	}

	return useruc.CreateUser{
		Email: r.Email,
		Name:  r.Name,
		Role:  r.Role,
		Photo: photo,
	}, nil
}

type UpdateRequest struct {
	Email       *string          `json:"email"`
	Name        *string          `json:"name"`
	Role        *domainuser.Role `json:"role"`
	Photo       *PhotoPayload    `json:"photo"`
	RemovePhoto bool             `json:"remove_photo"`
}

func (r UpdateRequest) toDTO() (useruc.UpdateUser, error) {
	photo, err := r.Photo.toInput()
	if err != nil {
		return useruc.UpdateUser{}, err
	}

	return useruc.UpdateUser{
		Email:       r.Email,
		Name:        r.Name,
		Role:        r.Role,
		Photo:       photo,
		RemovePhoto: r.RemovePhoto,
	}, nil
}

type PhotoPayload struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	DataBase64  string `json:"data_base64"`
}

func (p *PhotoPayload) toInput() (*useruc.PhotoInput, error) {
	if p == nil || p.DataBase64 == "" {
		return nil, nil
	}

	data, err := base64.StdEncoding.DecodeString(p.DataBase64)
	if err != nil {
		return nil, fmt.Errorf("decode photo: %w", err)
	}

	return &useruc.PhotoInput{
		Filename:    p.Filename,
		ContentType: p.ContentType,
		Data:        data,
	}, nil
}
