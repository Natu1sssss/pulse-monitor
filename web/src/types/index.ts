export type ServiceStatus = 'healthy' | 'degraded' | 'unhealthy' | 'unknown';

export interface Service {
  id: string;
  name: string;
  description?: string;
  endpoint: string;
  status: ServiceStatus;
  tags?: string[];
  created_at: string;
  updated_at: string;
  last_check_at?: string;
}

export type MetricType = 'latency' | 'error_rate' | 'throughput' | 'cpu' | 'memory' | 'custom';

export interface Metric {
  id: string;
  service_id: string;
  type: MetricType;
  name: string;
  value: number;
  unit?: string;
  labels?: Record<string, string>;
  timestamp: string;
}

export interface AggregatedMetric {
  timestamp: string;
  avg: number;
  min: number;
  max: number;
  count: number;
}

export type AlertSeverity = 'info' | 'warning' | 'critical';
export type AlertStatus = 'firing' | 'resolved';
export type Condition = 'gt' | 'lt' | 'eq';

export interface AlertRule {
  id: string;
  name: string;
  description?: string;
  service_id?: string;
  metric_type: MetricType;
  condition: Condition;
  threshold: number;
  duration: number;
  severity: AlertSeverity;
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface Alert {
  id: string;
  rule_id: string;
  service_id: string;
  status: AlertStatus;
  severity: AlertSeverity;
  message: string;
  value: number;
  fired_at: string;
  resolved_at?: string;
}

export interface WebSocketMessage {
  type: 'metric_update' | 'status_change' | 'alert_fired' | 'alert_resolved';
  payload: unknown;
}
