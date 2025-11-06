package client

import (
	"github.com/google/uuid"
)

type Service interface {
	CreateClient(createdBy uuid.UUID, req CreateClientRequest) (*ClientResponse, error)
	GetClientByID(id uuid.UUID) (*ClientResponse, error)
	GetAllClients() ([]ClientResponse, error)
	UpdateClient(id uuid.UUID, req UpdateClientRequest) (*ClientResponse, error)
	DeleteClient(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateClient(createdBy uuid.UUID, req CreateClientRequest) (*ClientResponse, error) {
	client := &Client{
		Name:         req.Name,
		ContactEmail: req.ContactEmail,
		CreatedBy:    createdBy,
	}

	if err := s.repo.Create(client); err != nil {
		return nil, err
	}

	return s.toResponse(client), nil
}

func (s *service) GetClientByID(id uuid.UUID) (*ClientResponse, error) {
	client, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(client), nil
}

func (s *service) GetAllClients() ([]ClientResponse, error) {
	clients, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]ClientResponse, len(clients))
	for i, client := range clients {
		responses[i] = *s.toResponse(&client)
	}
	return responses, nil
}

func (s *service) UpdateClient(id uuid.UUID, req UpdateClientRequest) (*ClientResponse, error) {
	client, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		client.Name = req.Name
	}
	if req.ContactEmail != "" {
		client.ContactEmail = req.ContactEmail
	}

	if err := s.repo.Update(client); err != nil {
		return nil, err
	}

	return s.toResponse(client), nil
}

func (s *service) DeleteClient(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *service) toResponse(client *Client) *ClientResponse {
	return &ClientResponse{
		ID:           client.ID,
		Name:         client.Name,
		ContactEmail: client.ContactEmail,
		CreatedBy:    client.CreatedBy,
		CreatedAt:    client.CreatedAt,
		UpdatedAt:    client.UpdatedAt,
	}
}
