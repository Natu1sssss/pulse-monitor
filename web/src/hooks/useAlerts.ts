import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '../api/client';
import type { Alert, AlertRule } from '../types';

export function useAlerts(limit = 100) {
  return useQuery({
    queryKey: ['alerts', limit],
    queryFn: () => api.get<Alert[]>(`/alerts?limit=${limit}`),
    refetchInterval: 30_000,
  });
}

export function useFiringAlerts() {
  return useQuery({
    queryKey: ['alerts', 'firing'],
    queryFn: () => api.get<Alert[]>('/alerts/firing'),
    refetchInterval: 10_000,
  });
}

export function useAlertRules() {
  return useQuery({
    queryKey: ['alert-rules'],
    queryFn: () => api.get<AlertRule[]>('/alerts/rules'),
  });
}

export function useResolveAlert() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => api.post(`/alerts/${id}/resolve`, {}),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['alerts'] });
    },
  });
}
