import { useQuery } from '@tanstack/react-query';
import { api } from '../api/client';

export function useAnalytics(period = '30d') {
  return useQuery({
    queryKey: ['analytics', period],
    queryFn: () => api.analytics.summary(period),
  });
}
