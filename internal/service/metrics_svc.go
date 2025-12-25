package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/user/pulse/internal/domain"
	"github.com/user/pulse/internal/repository"
	"github.com/user/pulse/internal/websocket"
)

type MetricsService struct {
	metricsRepo *repository.MetricsRepository
	serviceRepo *repository.ServiceRepository
	hub         *websocket.Hub
}

func NewMetricsService(metricsRepo *repository.MetricsRepository, serviceRepo *repository.ServiceRepository, hub *websocket.Hub) *MetricsService {
	return &MetricsService{
		metricsRepo: metricsRepo,
		serviceRepo: serviceRepo,
		hub:         hub,
	}
}

type PushMetricsInput struct {
	ServiceID uuid.UUID       `json:"service_id"`
	Metrics   []MetricInput   `json:"metrics"`
}

type MetricInput struct {
	Type      domain.MetricType `json:"type"`
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Unit      string            `json:"unit,omitempty"`
	Labels    domain.Labels     `json:"labels,omitempty"`
	Timestamp *time.Time        `json:"timestamp,omitempty"`
}

func (s *MetricsService) Push(ctx context.Context, input PushMetricsInput) error {
	if _, err := s.serviceRepo.GetByID(ctx, input.ServiceID); err != nil {
		return fmt.Errorf("service not found: %w", err)
	}

	metrics := make([]domain.Metric, len(input.Metrics))
	for i, m := range input.Metrics {
		ts := time.Now()
		if m.Timestamp != nil {
			ts = *m.Timestamp
		}

		metrics[i] = domain.Metric{
			ServiceID: input.ServiceID,
			Type:      m.Type,
			Name:      m.Name,
			Value:     m.Value,
			Unit:      m.Unit,
			Labels:    m.Labels,
			Timestamp: ts,
		}
	}

	if err := s.metricsRepo.InsertBatch(ctx, metrics); err != nil {
		return fmt.Errorf("insert metrics: %w", err)
	}

	s.hub.Broadcast(websocket.Message{
		Type: websocket.TypeMetricUpdate,
		Payload: map[string]any{
			"service_id": input.ServiceID,
			"count":      len(metrics),
			"timestamp":  time.Now(),
		},
	})

	return nil
}

type QueryMetricsInput struct {
	ServiceID  uuid.UUID         `json:"service_id"`
	MetricType domain.MetricType `json:"metric_type"`
	Start      time.Time         `json:"start"`
	End        time.Time         `json:"end"`
	Interval   time.Duration     `json:"interval"`
}

func (s *MetricsService) Query(ctx context.Context, input QueryMetricsInput) ([]domain.AggregatedMetric, error) {
	if input.End.IsZero() {
		input.End = time.Now()
	}
	if input.Start.IsZero() {
		input.Start = input.End.Add(-1 * time.Hour)
	}
	if input.Interval == 0 {
		input.Interval = time.Minute
	}

	query := domain.MetricsQuery{
		ServiceID:  input.ServiceID,
		MetricType: input.MetricType,
		TimeRange: domain.TimeRange{
			Start: input.Start,
			End:   input.End,
		},
		Interval: input.Interval,
	}

	metrics, err := s.metricsRepo.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query metrics: %w", err)
	}

	if metrics == nil {
		metrics = []domain.AggregatedMetric{}
	}

	return metrics, nil
}

func (s *MetricsService) GetLatest(ctx context.Context, serviceID uuid.UUID, metricType domain.MetricType) (*domain.Metric, error) {
	metric, err := s.metricsRepo.GetLatest(ctx, serviceID, metricType)
	if err != nil {
		return nil, fmt.Errorf("get latest metric: %w", err)
	}
	return metric, nil
}

func (s *MetricsService) Cleanup(ctx context.Context, retentionDays int) (int64, error) {
	before := time.Now().AddDate(0, 0, -retentionDays)
	deleted, err := s.metricsRepo.DeleteOlderThan(ctx, before)
	if err != nil {
		return 0, fmt.Errorf("cleanup metrics: %w", err)
	}
	return deleted, nil
}
