import { useSearchParams } from 'react-router-dom';
import { useTags } from '../hooks/useTags';
import { useCreateView, useDeleteView, useSavedViews } from '../hooks/useViews';
import type { TaskFilters } from '../types';

interface FilterBarProps {
  onNewTask: () => void;
}

export function FilterBar({ onNewTask }: FilterBarProps) {
  const [params, setParams] = useSearchParams();
  const { data: tags = [] } = useTags();
  const { data: views = [] } = useSavedViews();
  const createView = useCreateView();
  const deleteView = useDeleteView();

  const filters: TaskFilters = {
    q: params.get('q') || undefined,
    status: params.get('status') || undefined,
    priority: params.get('priority') || undefined,
    tag: params.get('tag') || undefined,
    due: params.get('due') || undefined,
    sort: params.get('sort') || undefined,
    parent: params.get('parent') || 'top_level',
  };

  const setFilter = (key: string, value: string) => {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    setParams(next);
  };

  const saveCurrentView = () => {
    const name = prompt('View name:');
    if (!name) return;
    createView.mutate({
      name,
      filters: Object.fromEntries(
        Object.entries(filters).filter(([, v]) => v) as [string, string][]
      ),
      sort: { field: filters.sort || 'position' },
    });
  };

  const applyView = (viewFilters: Record<string, string>) => {
    const next = new URLSearchParams();
    Object.entries(viewFilters).forEach(([k, v]) => next.set(k, v));
    setParams(next);
  };

  return (
    <div className="space-y-3 mb-6">
      <div className="flex flex-wrap gap-2 items-center">
        <input
          type="search"
          placeholder="Search tasks..."
          value={params.get('q') || ''}
          onChange={(e) => setFilter('q', e.target.value)}
          className="flex-1 min-w-[200px] px-3 py-2 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        />
        <button
          onClick={onNewTask}
          className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 rounded-lg text-sm font-medium"
        >
          + New Task
        </button>
      </div>

      <div className="flex flex-wrap gap-2">
        <select
          value={params.get('status') || ''}
          onChange={(e) => setFilter('status', e.target.value)}
          className="px-3 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        >
          <option value="">All statuses</option>
          <option value="todo">To Do</option>
          <option value="in_progress">In Progress</option>
          <option value="done">Done</option>
          <option value="cancelled">Cancelled</option>
        </select>

        <select
          value={params.get('priority') || ''}
          onChange={(e) => setFilter('priority', e.target.value)}
          className="px-3 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        >
          <option value="">All priorities</option>
          <option value="low">Low</option>
          <option value="medium">Medium</option>
          <option value="high">High</option>
          <option value="urgent">Urgent</option>
        </select>

        <select
          value={params.get('due') || ''}
          onChange={(e) => setFilter('due', e.target.value)}
          className="px-3 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        >
          <option value="">Any due date</option>
          <option value="overdue">Overdue</option>
          <option value="today">Due today</option>
          <option value="week">Due this week</option>
          <option value="none">No due date</option>
        </select>

        <select
          value={params.get('tag') || ''}
          onChange={(e) => setFilter('tag', e.target.value)}
          className="px-3 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        >
          <option value="">All tags</option>
          {tags.map((t) => (
            <option key={t.id} value={t.id}>{t.name}</option>
          ))}
        </select>

        <select
          value={params.get('sort') || ''}
          onChange={(e) => setFilter('sort', e.target.value)}
          className="px-3 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        >
          <option value="">Sort: position</option>
          <option value="due_date">Due date</option>
          <option value="priority">Priority</option>
          <option value="created_at">Created</option>
          <option value="updated_at">Updated</option>
          <option value="title">Title</option>
        </select>

        <button
          onClick={saveCurrentView}
          className="px-3 py-1.5 border border-slate-700 rounded-lg text-sm hover:bg-slate-800"
        >
          Save view
        </button>
      </div>

      {views.length > 0 && (
        <div className="flex flex-wrap gap-2">
          <span className="text-xs text-slate-500 self-center">Saved views:</span>
          {views.map((v) => (
            <span key={v.id} className="inline-flex items-center gap-1">
              <button
                onClick={() => applyView(v.filters)}
                className="px-2 py-1 text-xs bg-slate-800 hover:bg-slate-700 rounded"
              >
                {v.name}
              </button>
              <button
                onClick={() => deleteView.mutate(v.id)}
                className="text-xs text-slate-500 hover:text-red-400"
              >
                ×
              </button>
            </span>
          ))}
        </div>
      )}
    </div>
  );
}

export function filtersFromParams(params: URLSearchParams): TaskFilters {
  return {
    q: params.get('q') || undefined,
    status: params.get('status') || undefined,
    priority: params.get('priority') || undefined,
    tag: params.get('tag') || undefined,
    due: params.get('due') || undefined,
    sort: params.get('sort') || undefined,
    parent: params.get('parent') || 'top_level',
  };
}
