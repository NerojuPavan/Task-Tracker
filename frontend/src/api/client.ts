import type {
  AnalyticsSummary,
  CreateTaskInput,
  Notification,
  SavedView,
  Tag,
  Task,
  TaskFilters,
  UpdateTaskInput,
} from '../types';

const API_BASE = import.meta.env.VITE_API_URL || '/api/v1';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json', ...options?.headers },
    ...options,
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    const message = body?.error?.message || res.statusText;
    throw new Error(message);
  }

  if (res.status === 204) return undefined as T;
  const body = await res.json();
  return body.data as T;
}

function toQuery(params: Record<string, string | undefined>): string {
  const q = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => {
    if (v) q.set(k, v);
  });
  const s = q.toString();
  return s ? `?${s}` : '';
}

export const api = {
  tasks: {
    list: (filters: TaskFilters = {}) =>
      request<Task[]>(`/tasks${toQuery(filters as Record<string, string>)}`),
    get: (id: string) => request<Task>(`/tasks/${id}`),
    create: (data: CreateTaskInput) =>
      request<Task>('/tasks', { method: 'POST', body: JSON.stringify(data) }),
    update: (id: string, data: UpdateTaskInput) =>
      request<Task>(`/tasks/${id}`, { method: 'PATCH', body: JSON.stringify(data) }),
    delete: (id: string) =>
      request<void>(`/tasks/${id}`, { method: 'DELETE' }),
    reorder: (id: string, data: { status?: string; position?: number }) =>
      request<Task>(`/tasks/${id}/reorder`, { method: 'PATCH', body: JSON.stringify(data) }),
  },
  tags: {
    list: () => request<Tag[]>('/tags'),
    create: (data: { name: string; color?: string }) =>
      request<Tag>('/tags', { method: 'POST', body: JSON.stringify(data) }),
    update: (id: string, data: { name: string; color?: string }) =>
      request<Tag>(`/tags/${id}`, { method: 'PATCH', body: JSON.stringify(data) }),
    delete: (id: string) =>
      request<void>(`/tags/${id}`, { method: 'DELETE' }),
  },
  analytics: {
    summary: (period = '30d') =>
      request<AnalyticsSummary>(`/analytics/summary?period=${period}`),
  },
  notifications: {
    list: (unreadOnly = false) =>
      request<Notification[]>(`/notifications${unreadOnly ? '?unread=true' : ''}`),
    unreadCount: () => request<number>('/notifications/unread-count'),
    markRead: (id: string) =>
      request<void>(`/notifications/${id}/read`, { method: 'PATCH' }),
    markAllRead: () =>
      request<void>('/notifications/read-all', { method: 'POST' }),
  },
  views: {
    list: () => request<SavedView[]>('/views'),
    create: (data: { name: string; filters: object; sort: object }) =>
      request<SavedView>('/views', { method: 'POST', body: JSON.stringify(data) }),
    update: (id: string, data: { name: string; filters: object; sort: object }) =>
      request<SavedView>(`/views/${id}`, { method: 'PATCH', body: JSON.stringify(data) }),
    delete: (id: string) =>
      request<void>(`/views/${id}`, { method: 'DELETE' }),
  },
};
