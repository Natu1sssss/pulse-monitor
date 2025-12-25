import { useState } from 'react';
import { useServices, useCreateService } from '../hooks/useServices';
import { ServiceCard } from '../components/ServiceCard';

export function Services() {
  const { data: services, isLoading } = useServices();
  const createService = useCreateService();
  const [showForm, setShowForm] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    description: '',
    endpoint: '',
    tags: '',
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    await createService.mutateAsync({
      name: formData.name,
      description: formData.description || undefined,
      endpoint: formData.endpoint,
      tags: formData.tags ? formData.tags.split(',').map((t) => t.trim()) : undefined,
    });
    setFormData({ name: '', description: '', endpoint: '', tags: '' });
    setShowForm(false);
  };

  return (
    <div className="services-page">
      <div className="page-header">
        <h1>Services</h1>
        <button className="btn btn-primary" onClick={() => setShowForm(!showForm)}>
          {showForm ? 'Cancel' : 'Add Service'}
        </button>
      </div>

      {showForm && (
        <form className="form-card" onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="name">Name</label>
            <input
              id="name"
              type="text"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label htmlFor="endpoint">Endpoint</label>
            <input
              id="endpoint"
              type="text"
              placeholder="https://api.example.com/health"
              value={formData.endpoint}
              onChange={(e) => setFormData({ ...formData, endpoint: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label htmlFor="description">Description</label>
            <input
              id="description"
              type="text"
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
            />
          </div>
          <div className="form-group">
            <label htmlFor="tags">Tags (comma-separated)</label>
            <input
              id="tags"
              type="text"
              placeholder="production, api, critical"
              value={formData.tags}
              onChange={(e) => setFormData({ ...formData, tags: e.target.value })}
            />
          </div>
          <button type="submit" className="btn btn-primary" disabled={createService.isPending}>
            {createService.isPending ? 'Creating...' : 'Create Service'}
          </button>
        </form>
      )}

      {isLoading ? (
        <div className="loading">Loading services...</div>
      ) : services && services.length > 0 ? (
        <div className="services-grid">
          {services.map((service) => (
            <ServiceCard key={service.id} service={service} />
          ))}
        </div>
      ) : (
        <div className="empty-state">
          <p>No services registered yet. Add your first service to start monitoring.</p>
        </div>
      )}
    </div>
  );
}
