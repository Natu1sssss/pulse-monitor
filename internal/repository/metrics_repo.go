package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/user/pulse/internal/domain"
)

type MetricsRepository struct {
	db *Postgres
}

func NewMetricsRepository(db *Postgres) *MetricsRepository {
	return &MetricsRepository{db: db}
}

func (r *MetricsRepository) Insert(ctx context.Context, m *domain.Metric) error {
	query := `
		INSERT INTO metrics (id, service_id, type, name, value, unit, labels, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	m.ID = uuid.New()
	if m.Timestamp.IsZero() {
		m.Timestamp = time.Now()
	}

	labelsJSON, _ := json.Marshal(m.Labels)

	_, err := r.db.pool.Exec(ctx, query,
		m.ID, m.ServiceID, m.Type, m.Name, m.Value, m.Unit, labelsJSON, m.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("insert metric: %w", err)
	}

	return nil
}

func (r *MetricsRepository) InsertBatch(ctx context.Context, metrics []domain.Metric) error {
	if len(metrics) == 0 {
		return nil
	}

	query := `
		INSERT INTO metrics (id, service_id, type, name, value, unit, labels, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	for i := range metrics {
		m := &metrics[i]
		m.ID = uuid.New()
		if m.Timestamp.IsZero() {
			m.Timestamp = time.Now()
		}
		labelsJSON, _ := json.Marshal(m.Labels)
		
		_, err := r.db.pool.Exec(ctx, query, m.ID, m.ServiceID, m.Type, m.Name, m.Value, m.Unit, labelsJSON, m.Timestamp)
		if err != nil {
			return fmt.Errorf("insert metric: %w", err)
		}
	}

	return nil
}

func (r *MetricsRepository) Query(ctx context.Context, q domain.MetricsQuery) ([]domain.AggregatedMetric, error) {
	query := `
		SELECT 
			time_bucket($1::interval, timestamp) AS bucket,
			AVG(value) AS avg,
			MIN(value) AS min,
			MAX(value) AS max,
			COUNT(*) AS count
		FROM metrics
		WHERE service_id = $2 
			AND type = $3
			AND timestamp >= $4 
			AND timestamp <= $5
		GROUP BY bucket
		ORDER BY bucket
	`

	interval := fmt.Sprintf("%d seconds", int(q.Interval.Seconds()))
	if q.Interval == 0 {
		interval = "1 minute"
	}

	rows, err := r.db.pool.Query(ctx, query, interval, q.ServiceID, q.MetricType, q.TimeRange.Start, q.TimeRange.End)
	if err != nil {
		return nil, fmt.Errorf("query metrics: %w", err)
	}
	defer rows.Close()

	var results []domain.AggregatedMetric
	for rows.Next() {
		var m domain.AggregatedMetric
		if err := rows.Scan(&m.Timestamp, &m.Avg, &m.Min, &m.Max, &m.Count); err != nil {
			return nil, fmt.Errorf("scan metric: %w", err)
		}
		results = append(results, m)
	}

	return results, nil
}

func (r *MetricsRepository) GetLatest(ctx context.Context, serviceID uuid.UUID, metricType domain.MetricType) (*domain.Metric, error) {
	query := `
		SELECT id, service_id, type, name, value, unit, labels, timestamp
		FROM metrics
		WHERE service_id = $1 AND type = $2
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var m domain.Metric
	var labelsJSON []byte

	err := r.db.pool.QueryRow(ctx, query, serviceID, metricType).Scan(
		&m.ID, &m.ServiceID, &m.Type, &m.Name, &m.Value, &m.Unit, &labelsJSON, &m.Timestamp,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest metric: %w", err)
	}

	json.Unmarshal(labelsJSON, &m.Labels)

	return &m, nil
}

func (r *MetricsRepository) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	query := `DELETE FROM metrics WHERE timestamp < $1`

	tag, err := r.db.pool.Exec(ctx, query, before)
	if err != nil {
		return 0, fmt.Errorf("delete old metrics: %w", err)
	}

	return tag.RowsAffected(), nil
}
