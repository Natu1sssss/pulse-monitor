package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/user/pulse/internal/domain"
)

type AlertRepository struct {
	db *Postgres
}

func NewAlertRepository(db *Postgres) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) CreateRule(ctx context.Context, rule *domain.AlertRule) error {
	query := `
		INSERT INTO alert_rules (id, name, description, service_id, metric_type, condition, threshold, duration_seconds, severity, enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`

	rule.ID = uuid.New()

	err := r.db.pool.QueryRow(ctx, query,
		rule.ID, rule.Name, rule.Description, rule.ServiceID, rule.MetricType,
		rule.Condition, rule.Threshold, int(rule.Duration.Seconds()), rule.Severity, rule.Enabled,
	).Scan(&rule.CreatedAt, &rule.UpdatedAt)

	if err != nil {
		return fmt.Errorf("insert alert rule: %w", err)
	}

	return nil
}

func (r *AlertRepository) GetRule(ctx context.Context, id uuid.UUID) (*domain.AlertRule, error) {
	query := `
		SELECT id, name, description, service_id, metric_type, condition, threshold, duration_seconds, severity, enabled, created_at, updated_at
		FROM alert_rules WHERE id = $1
	`

	var rule domain.AlertRule
	var durationSec int

	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&rule.ID, &rule.Name, &rule.Description, &rule.ServiceID, &rule.MetricType,
		&rule.Condition, &rule.Threshold, &durationSec, &rule.Severity, &rule.Enabled,
		&rule.CreatedAt, &rule.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get alert rule: %w", err)
	}

	rule.Duration = time.Duration(durationSec) * time.Second

	return &rule, nil
}

func (r *AlertRepository) ListRules(ctx context.Context) ([]domain.AlertRule, error) {
	query := `
		SELECT id, name, description, service_id, metric_type, condition, threshold, duration_seconds, severity, enabled, created_at, updated_at
		FROM alert_rules ORDER BY name
	`

	rows, err := r.db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list alert rules: %w", err)
	}
	defer rows.Close()

	var rules []domain.AlertRule
	for rows.Next() {
		var rule domain.AlertRule
		var durationSec int

		if err := rows.Scan(
			&rule.ID, &rule.Name, &rule.Description, &rule.ServiceID, &rule.MetricType,
			&rule.Condition, &rule.Threshold, &durationSec, &rule.Severity, &rule.Enabled,
			&rule.CreatedAt, &rule.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan alert rule: %w", err)
		}

		rule.Duration = time.Duration(durationSec) * time.Second
		rules = append(rules, rule)
	}

	return rules, nil
}

func (r *AlertRepository) ListEnabledRules(ctx context.Context) ([]domain.AlertRule, error) {
	query := `
		SELECT id, name, description, service_id, metric_type, condition, threshold, duration_seconds, severity, enabled, created_at, updated_at
		FROM alert_rules WHERE enabled = true
	`

	rows, err := r.db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list enabled rules: %w", err)
	}
	defer rows.Close()

	var rules []domain.AlertRule
	for rows.Next() {
		var rule domain.AlertRule
		var durationSec int

		if err := rows.Scan(
			&rule.ID, &rule.Name, &rule.Description, &rule.ServiceID, &rule.MetricType,
			&rule.Condition, &rule.Threshold, &durationSec, &rule.Severity, &rule.Enabled,
			&rule.CreatedAt, &rule.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan alert rule: %w", err)
		}

		rule.Duration = time.Duration(durationSec) * time.Second
		rules = append(rules, rule)
	}

	return rules, nil
}

func (r *AlertRepository) UpdateRule(ctx context.Context, rule *domain.AlertRule) error {
	query := `
		UPDATE alert_rules 
		SET name = $2, description = $3, service_id = $4, metric_type = $5, condition = $6, 
			threshold = $7, duration_seconds = $8, severity = $9, enabled = $10
		WHERE id = $1
		RETURNING updated_at
	`

	err := r.db.pool.QueryRow(ctx, query,
		rule.ID, rule.Name, rule.Description, rule.ServiceID, rule.MetricType,
		rule.Condition, rule.Threshold, int(rule.Duration.Seconds()), rule.Severity, rule.Enabled,
	).Scan(&rule.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update alert rule: %w", err)
	}

	return nil
}

func (r *AlertRepository) DeleteRule(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM alert_rules WHERE id = $1`

	tag, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete alert rule: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *AlertRepository) CreateAlert(ctx context.Context, alert *domain.Alert) error {
	query := `
		INSERT INTO alerts (id, rule_id, service_id, status, severity, message, value, fired_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	alert.ID = uuid.New()
	alert.FiredAt = time.Now()

	_, err := r.db.pool.Exec(ctx, query,
		alert.ID, alert.RuleID, alert.ServiceID, alert.Status, alert.Severity, alert.Message, alert.Value, alert.FiredAt,
	)
	if err != nil {
		return fmt.Errorf("insert alert: %w", err)
	}

	return nil
}

func (r *AlertRepository) ListAlerts(ctx context.Context, limit int) ([]domain.Alert, error) {
	query := `
		SELECT id, rule_id, service_id, status, severity, message, value, fired_at, resolved_at
		FROM alerts ORDER BY fired_at DESC LIMIT $1
	`

	rows, err := r.db.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()

	var alerts []domain.Alert
	for rows.Next() {
		var a domain.Alert
		if err := rows.Scan(
			&a.ID, &a.RuleID, &a.ServiceID, &a.Status, &a.Severity, &a.Message, &a.Value, &a.FiredAt, &a.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("scan alert: %w", err)
		}
		alerts = append(alerts, a)
	}

	return alerts, nil
}

func (r *AlertRepository) ListFiringAlerts(ctx context.Context) ([]domain.Alert, error) {
	query := `
		SELECT id, rule_id, service_id, status, severity, message, value, fired_at, resolved_at
		FROM alerts WHERE status = 'firing' ORDER BY fired_at DESC
	`

	rows, err := r.db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list firing alerts: %w", err)
	}
	defer rows.Close()

	var alerts []domain.Alert
	for rows.Next() {
		var a domain.Alert
		if err := rows.Scan(
			&a.ID, &a.RuleID, &a.ServiceID, &a.Status, &a.Severity, &a.Message, &a.Value, &a.FiredAt, &a.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("scan alert: %w", err)
		}
		alerts = append(alerts, a)
	}

	return alerts, nil
}

func (r *AlertRepository) ResolveAlert(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE alerts SET status = 'resolved', resolved_at = NOW() WHERE id = $1`

	tag, err := r.db.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("resolve alert: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
