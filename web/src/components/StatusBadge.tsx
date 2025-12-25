import clsx from 'clsx';
import type { ServiceStatus, AlertSeverity } from '../types';

interface StatusBadgeProps {
  status: ServiceStatus | AlertSeverity;
  size?: 'sm' | 'md';
}

const statusLabels: Record<string, string> = {
  healthy: 'Healthy',
  degraded: 'Degraded',
  unhealthy: 'Unhealthy',
  unknown: 'Unknown',
  info: 'Info',
  warning: 'Warning',
  critical: 'Critical',
};

export function StatusBadge({ status, size = 'md' }: StatusBadgeProps) {
  return (
    <span className={clsx('status-badge', `status-${status}`, `size-${size}`)}>
      {statusLabels[status] || status}
    </span>
  );
}
