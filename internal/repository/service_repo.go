package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/user/pulse/internal/domain"
)

var ErrNotFound = errors.New("not found")

type ServiceRepository struct {
	db *Postgres
}

func NewServiceRepository(db *Postgres) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) Create(ctx context.Context, svc *domain.Service) error {
	query := `
		INSERT INTO services (id, name, description, endpoint, status, tags)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`

	svc.ID = uuid.New()
	svc.Status = domain.StatusUnknown

	err := r.db.pool.QueryRow(ctx, query,
		svc.ID, svc.Name, svc.Description, svc.Endpoint, svc.Status, svc.Tags,
	).Scan(&svc.CreatedAt, &svc.UpdatedAt)

	if err != nil {
		return fmt.Errorf("insert service: %w", err)
	}

	return nil
}

func (r *ServiceRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Service, error) {
	query := `
		SELECT id, name, description, endpoint, status, tags, created_at, updated_at, last_check_at
		FROM services WHERE id = $1
	`

	var svc domain.Service
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&svc.ID, &svc.Name, &svc.Description, &svc.Endpoint,
		&svc.Status, &svc.Tags, &svc.CreatedAt, &svc.UpdatedAt, &svc.LastCheckAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get service: %w", err)
	}

	return &svc, nil
}

func (r *ServiceRepository) List(ctx context.Context) ([]domain.Service, error) {
	query := `
		SELECT id, name, description, endpoint, status, tags, created_at, updated_at, last_check_at
		FROM services ORDER BY name
	`

	rows, err := r.db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}
	defer rows.Close()

	var services []domain.Service
	for rows.Next() {
		var svc domain.Service
		if err := rows.Scan(
			&svc.ID, &svc.Name, &svc.Description, &svc.Endpoint,
			&svc.Status, &svc.Tags, &svc.CreatedAt, &svc.UpdatedAt, &svc.LastCheckAt,
		); err != nil {
			return nil, fmt.Errorf("scan service: %w", err)
		}
		services = append(services, svc)
	}

	return services, nil
}

func (r *ServiceRepository) Update(ctx context.Context, svc *domain.Service) error {
	query := `
		UPDATE services 
		SET name = $2, description = $3, endpoint = $4, status = $5, tags = $6
		WHERE id = $1
		RETURNING updated_at
	`

	err := r.db.pool.QueryRow(ctx, query,
		svc.ID, svc.Name, svc.Description, svc.Endpoint, svc.Status, svc.Tags,
	).Scan(&svc.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update service: %w", err)
	}

	return nil
}

func (r *ServiceRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ServiceStatus) error {
	query := `UPDATE services SET status = $2, last_check_at = NOW() WHERE id = $1`

	tag, err := r.db.pool.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *ServiceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM services WHERE id = $1`

	tag, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete service: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
