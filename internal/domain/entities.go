package domain

import (
	"time"

	"github.com/google/uuid"
)

type ServiceStatus string

const (
	StatusHealthy   ServiceStatus = "healthy"
	StatusDegraded  ServiceStatus = "degraded"
	StatusUnhealthy ServiceStatus = "unhealthy"
	StatusUnknown   ServiceStatus = "unknown"
)

type Service struct {
	ID          uuid.UUID     `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	Endpoint    string        `json:"endpoint"`
	Status      ServiceStatus `json:"status"`
	Tags        []string      `json:"tags,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	LastCheckAt *time.Time    `json:"last_check_at,omitempty"`
}

type MetricType string

const (
	MetricLatency    MetricType = "latency"
	MetricErrorRate  MetricType = "error_rate"
	MetricThroughput MetricType = "throughput"
	MetricCPU        MetricType = "cpu"
	MetricMemory     MetricType = "memory"
	MetricCustom     MetricType = "custom"
)

type Metric struct {
	ID        uuid.UUID  `json:"id"`
	ServiceID uuid.UUID  `json:"service_id"`
	Type      MetricType `json:"type"`
	Name      string     `json:"name"`
	Value     float64    `json:"value"`
	Unit      string     `json:"unit,omitempty"`
	Labels    Labels     `json:"labels,omitempty"`
	Timestamp time.Time  `json:"timestamp"`
}

type Labels map[string]string

type MetricsBatch struct {
	ServiceID uuid.UUID `json:"service_id"`
	Metrics   []Metric  `json:"metrics"`
}

type AlertSeverity string

const (
	SeverityInfo     AlertSeverity = "info"
	SeverityWarning  AlertSeverity = "warning"
	SeverityCritical AlertSeverity = "critical"
)

type AlertStatus string

const (
	AlertFiring   AlertStatus = "firing"
	AlertResolved AlertStatus = "resolved"
)

type AlertRule struct {
	ID          uuid.UUID     `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	ServiceID   *uuid.UUID    `json:"service_id,omitempty"`
	MetricType  MetricType    `json:"metric_type"`
	Condition   Condition     `json:"condition"`
	Threshold   float64       `json:"threshold"`
	Duration    time.Duration `json:"duration"`
	Severity    AlertSeverity `json:"severity"`
	Enabled     bool          `json:"enabled"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type Condition string

const (
	ConditionGreaterThan Condition = "gt"
	ConditionLessThan    Condition = "lt"
	ConditionEquals      Condition = "eq"
)

type Alert struct {
	ID         uuid.UUID     `json:"id"`
	RuleID     uuid.UUID     `json:"rule_id"`
	ServiceID  uuid.UUID     `json:"service_id"`
	Status     AlertStatus   `json:"status"`
	Severity   AlertSeverity `json:"severity"`
	Message    string        `json:"message"`
	Value      float64       `json:"value"`
	FiredAt    time.Time     `json:"fired_at"`
	ResolvedAt *time.Time    `json:"resolved_at,omitempty"`
}

type TimeRange struct {
	Start time.Time
	End   time.Time
}

type MetricsQuery struct {
	ServiceID  uuid.UUID
	MetricType MetricType
	TimeRange  TimeRange
	Interval   time.Duration
}

type AggregatedMetric struct {
	Timestamp time.Time `json:"timestamp"`
	Avg       float64   `json:"avg"`
	Min       float64   `json:"min"`
	Max       float64   `json:"max"`
	Count     int64     `json:"count"`
}
