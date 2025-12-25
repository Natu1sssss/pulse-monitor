import { useParams, useNavigate } from 'react-router-dom';
import { useService, useDeleteService } from '../hooks/useServices';
import { useMetrics } from '../hooks/useMetrics';
import { StatusBadge } from '../components/StatusBadge';
import { MetricsChart } from '../components/MetricsChart';
import { format, subHours } from 'date-fns';

export function ServiceDetail() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: service, isLoading } = useService(id!);
  const deleteService = useDeleteService();

  const now = new Date();
  const hourAgo = subHours(now, 1);

  const { data: latencyMetrics } = useMetrics({
    serviceId: id!,
    type: 'latency',
    start: hourAgo.toISOString(),
    end: now.toISOString(),
    interval: 60,
  });

  const { data: errorMetrics } = useMetrics({
    serviceId: id!,
    type: 'error_rate',
    start: hourAgo.toISOString(),
    end: now.toISOString(),
    interval: 60,
  });

  const handleDelete = async () => {
    if (window.confirm('Are you sure you want to delete this service?')) {
      await deleteService.mutateAsync(id!);
      navigate('/services');
    }
  };

  if (isLoading) {
    return <div className="loading">Loading service...</div>;
  }

  if (!service) {
    return <div className="error">Service not found</div>;
  }

  return (
    <div className="service-detail">
      <div className="page-header">
        <div className="header-left">
          <button className="btn btn-ghost" onClick={() => navigate('/services')}>
            ← Back
          </button>
          <h1>{service.name}</h1>
          <StatusBadge status={service.status} />
        </div>
        <button className="btn btn-danger" onClick={handleDelete}>
          Delete
        </button>
      </div>

      <div className="service-info">
        <div className="info-grid">
          <div className="info-item">
            <span className="info-label">Endpoint</span>
            <span className="info-value">{service.endpoint}</span>
          </div>
          <div className="info-item">
            <span className="info-label">Created</span>
            <span className="info-value">
              {format(new Date(service.created_at), 'PPpp')}
            </span>
          </div>
          {service.last_check_at && (
            <div className="info-item">
              <span className="info-label">Last Check</span>
              <span className="info-value">
                {format(new Date(service.last_check_at), 'PPpp')}
              </span>
            </div>
          )}
        </div>

        {service.description && (
          <p className="service-description">{service.description}</p>
        )}

        {service.tags && service.tags.length > 0 && (
          <div className="service-tags">
            {service.tags.map((tag) => (
              <span key={tag} className="tag">{tag}</span>
            ))}
          </div>
        )}
      </div>

      <div className="metrics-section">
        <h2>Metrics (Last Hour)</h2>
        <div className="charts-grid">
          <MetricsChart
            data={latencyMetrics ?? []}
            title="Latency"
            unit="ms"
            color="#3b82f6"
          />
          <MetricsChart
            data={errorMetrics ?? []}
            title="Error Rate"
            unit="%"
            color="#ef4444"
          />
        </div>
      </div>
    </div>
  );
}
