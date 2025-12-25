package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/user/pulse/internal/domain"
	"github.com/user/pulse/internal/repository"
	"github.com/user/pulse/internal/websocket"
)

type AlertService struct {
	alertRepo   *repository.AlertRepository
	metricsRepo *repository.MetricsRepository
	hub         *websocket.Hub
}

func NewAlertService(alertRepo *repository.AlertRepository, metricsRepo *repository.MetricsRepository, hub *websocket.Hub) *AlertService {
	return &AlertService{
		alertRepo:   alertRepo,
		metricsRepo: metricsRepo,
		hub:         hub,
	}
}

type CreateRuleInput struct {
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	ServiceID   *uuid.UUID          `json:"service_id,omitempty"`
	MetricType  domain.MetricType   `json:"metric_type"`
	Condition   domain.Condition    `json:"condition"`
	Threshold   float64             `json:"threshold"`
	Duration    int                 `json:"duration_seconds"`
	Severity    domain.AlertSeverity `json:"severity"`
}

func (s *AlertService) CreateRule(ctx context.Context, input CreateRuleInput) (*domain.AlertRule, error) {
	if err := s.validateRuleInput(input); err != nil {
		return nil, err
	}

	rule := &domain.AlertRule{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		ServiceID:   input.ServiceID,
		MetricType:  input.MetricType,
		Condition:   input.Condition,
		Threshold:   input.Threshold,
		Duration:    time.Duration(input.Duration) * time.Second,
		Severity:    input.Severity,
		Enabled:     true,
	}

	if err := s.alertRepo.CreateRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}

	return rule, nil
}

func (s *AlertService) validateRuleInput(input CreateRuleInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if input.MetricType == "" {
		return fmt.Errorf("%w: metric_type is required", ErrInvalidInput)
	}
	if input.Condition == "" {
		return fmt.Errorf("%w: condition is required", ErrInvalidInput)
	}
	if input.Severity == "" {
		input.Severity = domain.SeverityWarning
	}
	return nil
}

func (s *AlertService) GetRule(ctx context.Context, id uuid.UUID) (*domain.AlertRule, error) {
	rule, err := s.alertRepo.GetRule(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get rule: %w", err)
	}
	return rule, nil
}

func (s *AlertService) ListRules(ctx context.Context) ([]domain.AlertRule, error) {
	rules, err := s.alertRepo.ListRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", err)
	}
	if rules == nil {
		rules = []domain.AlertRule{}
	}
	return rules, nil
}

type UpdateRuleInput struct {
	Name        *string              `json:"name,omitempty"`
	Description *string              `json:"description,omitempty"`
	Threshold   *float64             `json:"threshold,omitempty"`
	Duration    *int                 `json:"duration_seconds,omitempty"`
	Severity    *domain.AlertSeverity `json:"severity,omitempty"`
	Enabled     *bool                `json:"enabled,omitempty"`
}

func (s *AlertService) UpdateRule(ctx context.Context, id uuid.UUID, input UpdateRuleInput) (*domain.AlertRule, error) {
	rule, err := s.alertRepo.GetRule(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get rule: %w", err)
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
		}
		rule.Name = name
	}
	if input.Description != nil {
		rule.Description = strings.TrimSpace(*input.Description)
	}
	if input.Threshold != nil {
		rule.Threshold = *input.Threshold
	}
	if input.Duration != nil {
		rule.Duration = time.Duration(*input.Duration) * time.Second
	}
	if input.Severity != nil {
		rule.Severity = *input.Severity
	}
	if input.Enabled != nil {
		rule.Enabled = *input.Enabled
	}

	if err := s.alertRepo.UpdateRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("update rule: %w", err)
	}

	return rule, nil
}

func (s *AlertService) DeleteRule(ctx context.Context, id uuid.UUID) error {
	err := s.alertRepo.DeleteRule(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete rule: %w", err)
	}
	return nil
}

func (s *AlertService) ListAlerts(ctx context.Context, limit int) ([]domain.Alert, error) {
	if limit <= 0 {
		limit = 100
	}
	alerts, err := s.alertRepo.ListAlerts(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	if alerts == nil {
		alerts = []domain.Alert{}
	}
	return alerts, nil
}

func (s *AlertService) ListFiringAlerts(ctx context.Context) ([]domain.Alert, error) {
	alerts, err := s.alertRepo.ListFiringAlerts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list firing alerts: %w", err)
	}
	if alerts == nil {
		alerts = []domain.Alert{}
	}
	return alerts, nil
}

func (s *AlertService) FireAlert(ctx context.Context, rule *domain.AlertRule, serviceID uuid.UUID, value float64) error {
	alert := &domain.Alert{
		RuleID:    rule.ID,
		ServiceID: serviceID,
		Status:    domain.AlertFiring,
		Severity:  rule.Severity,
		Message:   fmt.Sprintf("Alert: %s - value %.2f %s threshold %.2f", rule.Name, value, rule.Condition, rule.Threshold),
		Value:     value,
	}

	if err := s.alertRepo.CreateAlert(ctx, alert); err != nil {
		return fmt.Errorf("create alert: %w", err)
	}

	s.hub.Broadcast(websocket.Message{
		Type:    websocket.TypeAlertFired,
		Payload: alert,
	})

	return nil
}

func (s *AlertService) ResolveAlert(ctx context.Context, id uuid.UUID) error {
	err := s.alertRepo.ResolveAlert(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("resolve alert: %w", err)
	}

	s.hub.Broadcast(websocket.Message{
		Type: websocket.TypeAlertResolved,
		Payload: map[string]any{
			"alert_id":    id,
			"resolved_at": time.Now(),
		},
	})

	return nil
}
