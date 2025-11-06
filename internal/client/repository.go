package client

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	Create(client *Client) error
	FindByID(id uuid.UUID) (*Client, error)
	FindAll() ([]Client, error)
	Update(client *Client) error
	Delete(id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(client *Client) error {
	return r.db.Create(client).Error
}

func (r *repository) FindByID(id uuid.UUID) (*Client, error) {
	var client Client
	err := r.db.Where("id = ?", id).First(&client).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("client not found")
		}
		return nil, err
	}
	return &client, nil
}

func (r *repository) FindAll() ([]Client, error) {
	var clients []Client
	err := r.db.Find(&clients).Error
	return clients, err
}

func (r *repository) Update(client *Client) error {
	return r.db.Save(client).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Client{}, id).Error
}
