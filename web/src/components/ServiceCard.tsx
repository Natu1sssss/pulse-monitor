import { Link } from 'react-router-dom';
import { format } from 'date-fns';
import { StatusBadge } from './StatusBadge';
import type { Service } from '../types';

interface ServiceCardProps {
  service: Service;
}

export function ServiceCard({ service }: ServiceCardProps) {
  return (
    <Link to={`/services/${service.id}`} className="service-card">
      <div className="service-card-header">
        <h3 className="service-name">{service.name}</h3>
        <StatusBadge status={service.status} />
      </div>

      {service.description && (
        <p className="service-description">{service.description}</p>
      )}

      <div className="service-meta">
        <span className="service-endpoint">{service.endpoint}</span>
        {service.last_check_at && (
          <span className="service-check">
            Last check: {format(new Date(service.last_check_at), 'HH:mm:ss')}
          </span>
        )}
      </div>

      {service.tags && service.tags.length > 0 && (
        <div className="service-tags">
          {service.tags.map((tag) => (
            <span key={tag} className="tag">{tag}</span>
          ))}
        </div>
      )}
    </Link>
  );
}
