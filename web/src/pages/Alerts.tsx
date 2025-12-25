import { useAlerts, useFiringAlerts, useResolveAlert } from '../hooks/useAlerts';
import { StatusBadge } from '../components/StatusBadge';
import { format } from 'date-fns';
import clsx from 'clsx';

export function Alerts() {
  const { data: allAlerts, isLoading } = useAlerts();
  const { data: firingAlerts } = useFiringAlerts();
  const resolveAlert = useResolveAlert();

  const handleResolve = async (id: string) => {
    await resolveAlert.mutateAsync(id);
  };

  return (
    <div className="alerts-page">
      <div className="page-header">
        <h1>Alerts</h1>
        {firingAlerts && firingAlerts.length > 0 && (
          <span className="firing-count">{firingAlerts.length} firing</span>
        )}
      </div>

      {isLoading ? (
        <div className="loading">Loading alerts...</div>
      ) : allAlerts && allAlerts.length > 0 ? (
        <div className="alerts-table">
          <table>
            <thead>
              <tr>
                <th>Status</th>
                <th>Severity</th>
                <th>Message</th>
                <th>Value</th>
                <th>Fired At</th>
                <th>Resolved At</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {allAlerts.map((alert) => (
                <tr key={alert.id} className={clsx(alert.status === 'firing' && 'firing')}>
                  <td>
                    <span className={clsx('status-indicator', alert.status)}>
                      {alert.status}
                    </span>
                  </td>
                  <td>
                    <StatusBadge status={alert.severity} size="sm" />
                  </td>
                  <td className="message-cell">{alert.message}</td>
                  <td>{alert.value.toFixed(2)}</td>
                  <td>{format(new Date(alert.fired_at), 'PP HH:mm:ss')}</td>
                  <td>
                    {alert.resolved_at
                      ? format(new Date(alert.resolved_at), 'PP HH:mm:ss')
                      : '-'}
                  </td>
                  <td>
                    {alert.status === 'firing' && (
                      <button
                        className="btn btn-sm"
                        onClick={() => handleResolve(alert.id)}
                        disabled={resolveAlert.isPending}
                      >
                        Resolve
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <div className="empty-state">
          <p>No alerts recorded yet.</p>
        </div>
      )}
    </div>
  );
}
