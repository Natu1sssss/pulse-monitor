import { useServices } from '../hooks/useServices';
import { useFiringAlerts } from '../hooks/useAlerts';
import { ServiceCard } from '../components/ServiceCard';
import { StatusBadge } from '../components/StatusBadge';
import { format } from 'date-fns';

export function Dashboard() {
  const { data: services, isLoading: servicesLoading } = useServices();
  const { data: firingAlerts } = useFiringAlerts();

  const stats = {
    total: services?.length ?? 0,
    healthy: services?.filter((s) => s.status === 'healthy').length ?? 0,
    degraded: services?.filter((s) => s.status === 'degraded').length ?? 0,
    unhealthy: services?.filter((s) => s.status === 'unhealthy').length ?? 0,
  };

  return (
    <div className="dashboard">
      <div className="page-header">
        <h1>Dashboard</h1>
      </div>

      <div className="stats-grid">
        <div className="stat-card">
          <span className="stat-value">{stats.total}</span>
          <span className="stat-label">Total Services</span>
        </div>
        <div className="stat-card stat-healthy">
          <span className="stat-value">{stats.healthy}</span>
          <span className="stat-label">Healthy</span>
        </div>
        <div className="stat-card stat-degraded">
          <span className="stat-value">{stats.degraded}</span>
          <span className="stat-label">Degraded</span>
        </div>
        <div className="stat-card stat-unhealthy">
          <span className="stat-value">{stats.unhealthy}</span>
          <span className="stat-label">Unhealthy</span>
        </div>
      </div>

      {firingAlerts && firingAlerts.length > 0 && (
        <section className="section">
          <h2>Active Alerts</h2>
          <div className="alerts-list">
            {firingAlerts.slice(0, 5).map((alert) => (
              <div key={alert.id} className="alert-item">
                <StatusBadge status={alert.severity} size="sm" />
                <span className="alert-message">{alert.message}</span>
                <span className="alert-time">
                  {format(new Date(alert.fired_at), 'HH:mm:ss')}
                </span>
              </div>
            ))}
          </div>
        </section>
      )}

      <section className="section">
        <h2>Services</h2>
        {servicesLoading ? (
          <div className="loading">Loading services...</div>
        ) : services && services.length > 0 ? (
          <div className="services-grid">
            {services.map((service) => (
              <ServiceCard key={service.id} service={service} />
            ))}
          </div>
        ) : (
          <div className="empty-state">
            <p>No services registered yet.</p>
          </div>
        )}
      </section>
    </div>
  );
}
