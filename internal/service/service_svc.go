package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/user/pulse/internal/domain"
	"github.com/user/pulse/internal/repository"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)

type ServiceService struct {
	repo *repository.ServiceRepository
}

func NewServiceService(repo *repository.ServiceRepository) *ServiceService {
	return &ServiceService{repo: repo}
}

type CreateServiceInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Endpoint    string   `json:"endpoint"`
	Tags        []string `json:"tags"`
}

func (s *ServiceService) Create(ctx context.Context, input CreateServiceInput) (*domain.Service, error) {
	if err := s.validateInput(input); err != nil {
		return nil, err
	}

	svc := &domain.Service{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		Endpoint:    strings.TrimSpace(input.Endpoint),
		Tags:        input.Tags,
	}

	if err := s.repo.Create(ctx, svc); err != nil {
		return nil, fmt.Errorf("create service: %w", err)
	}

	return svc, nil
}

func (s *ServiceService) validateInput(input CreateServiceInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if len(input.Name) > 255 {
		return fmt.Errorf("%w: name too long", ErrInvalidInput)
	}
	if strings.TrimSpace(input.Endpoint) == "" {
		return fmt.Errorf("%w: endpoint is required", ErrInvalidInput)
	}
	return nil
}

func (s *ServiceService) Get(ctx context.Context, id uuid.UUID) (*domain.Service, error) {
	svc, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get service: %w", err)
	}
	return svc, nil
}

func (s *ServiceService) List(ctx context.Context) ([]domain.Service, error) {
	services, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}
	if services == nil {
		services = []domain.Service{}
	}
	return services, nil
}

type UpdateServiceInput struct {
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Endpoint    *string  `json:"endpoint,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

func (s *ServiceService) Update(ctx context.Context, id uuid.UUID, input UpdateServiceInput) (*domain.Service, error) {
	svc, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get service: %w", err)
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
		}
		svc.Name = name
	}
	if input.Description != nil {
		svc.Description = strings.TrimSpace(*input.Description)
	}
	if input.Endpoint != nil {
		endpoint := strings.TrimSpace(*input.Endpoint)
		if endpoint == "" {
			return nil, fmt.Errorf("%w: endpoint cannot be empty", ErrInvalidInput)
		}
		svc.Endpoint = endpoint
	}
	if input.Tags != nil {
		svc.Tags = input.Tags
	}

	if err := s.repo.Update(ctx, svc); err != nil {
		return nil, fmt.Errorf("update service: %w", err)
	}

	return svc, nil
}

func (s *ServiceService) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	return nil
}

func (s *ServiceService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ServiceStatus) error {
	err := s.repo.UpdateStatus(ctx, id, status)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	return nil
}
