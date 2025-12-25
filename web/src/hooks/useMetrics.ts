import { useQuery } from '@tanstack/react-query';
import { api } from '../api/client';
import type { AggregatedMetric, MetricType } from '../types';

interface MetricsQueryParams {
  serviceId: string;
  type: MetricType;
  start?: string;
  end?: string;
  interval?: number;
}

export function useMetrics({ serviceId, type, start, end, interval }: MetricsQueryParams) {
  const params = new URLSearchParams({ type });
  if (start) params.set('start', start);
  if (end) params.set('end', end);
  if (interval) params.set('interval', String(interval));

  return useQuery({
    queryKey: ['metrics', serviceId, type, start, end, interval],
    queryFn: () => api.get<AggregatedMetric[]>(`/metrics/${serviceId}?${params}`),
    enabled: !!serviceId,
    refetchInterval: 30_000,
  });
}
