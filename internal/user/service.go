package user

import (
	"errors"

	"github.com/google/uuid"
	"github.com/nasriadzlani/medmon-be-svc/pkg/utils"
)

type Service interface {
	CreateUser(req CreateUserRequest) (*UserResponse, error)
	GetUserByID(id uuid.UUID) (*UserResponse, error)
	GetUserByEmail(email string) (*User, error)
	GetAllUsers() ([]UserResponse, error)
	UpdateUser(id uuid.UUID, req UpdateUserRequest) (*UserResponse, error)
	DeleteUser(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateUser(req CreateUserRequest) (*UserResponse, error) {
	// Check if user already exists
	existing, _ := s.repo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Role:         req.Role,
		Organization: req.Organization,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return s.toResponse(user), nil
}

func (s *service) GetUserByID(id uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(user), nil
}

func (s *service) GetUserByEmail(email string) (*User, error) {
	return s.repo.FindByEmail(email)
}

func (s *service) GetAllUsers() ([]UserResponse, error) {
	users, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]UserResponse, len(users))
	for i, user := range users {
		responses[i] = *s.toResponse(&user)
	}
	return responses, nil
}

func (s *service) UpdateUser(id uuid.UUID, req UpdateUserRequest) (*UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Organization != "" {
		user.Organization = req.Organization
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return s.toResponse(user), nil
}

func (s *service) DeleteUser(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *service) toResponse(user *User) *UserResponse {
	return &UserResponse{
		ID:           user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		Role:         user.Role,
		Organization: user.Organization,
		CreatedAt:    user.CreatedAt,
		LastLogin:    user.LastLogin,
	}
}
