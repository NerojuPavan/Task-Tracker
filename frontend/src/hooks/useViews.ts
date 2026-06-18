import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../api/client';

export function useSavedViews() {
  return useQuery({
    queryKey: ['views'],
    queryFn: () => api.views.list(),
  });
}

export function useCreateView() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: { name: string; filters: object; sort: object }) =>
      api.views.create(data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['views'] }),
  });
}

export function useDeleteView() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.views.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['views'] }),
  });
}
