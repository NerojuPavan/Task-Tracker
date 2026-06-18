export type TaskStatus = 'todo' | 'in_progress' | 'done' | 'cancelled';
export type TaskPriority = 'low' | 'medium' | 'high' | 'urgent';

export interface Tag {
  id: string;
  name: string;
  color: string;
  count?: number;
}

export interface Task {
  id: string;
  parent_id?: string | null;
  title: string;
  description: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date?: string | null;
  position: number;
  completed_at?: string | null;
  created_at: string;
  updated_at: string;
  tags?: Tag[];
  subtasks?: Task[];
  subtask_total?: number;
  subtask_done?: number;
}

export interface Notification {
  id: string;
  task_id: string;
  type: string;
  message: string;
  read: boolean;
  created_at: string;
}

export interface SavedView {
  id: string;
  name: string;
  filters: Record<string, string>;
  sort: Record<string, string>;
  created_at: string;
}

export interface TaskFilters {
  status?: string;
  priority?: string;
  tag?: string;
  q?: string;
  due?: string;
  parent?: string;
  sort?: string;
}

export interface StatusCount {
  status: TaskStatus;
  count: number;
}

export interface PriorityCount {
  priority: TaskPriority;
  count: number;
}

export interface TagCount {
  tag_id: string;
  name: string;
  color: string;
  count: number;
}

export interface CompletionPoint {
  date: string;
  count: number;
}

export interface AnalyticsSummary {
  period: string;
  total_tasks: number;
  open_tasks: number;
  overdue_count: number;
  due_soon_count: number;
  completion_rate: number;
  avg_cycle_time_days?: number | null;
  avg_subtask_progress?: number | null;
  by_status: StatusCount[];
  by_priority: PriorityCount[];
  by_tag: TagCount[];
  completed_over_time: CompletionPoint[];
}

export interface CreateTaskInput {
  title: string;
  description?: string;
  status?: TaskStatus;
  priority?: TaskPriority;
  due_date?: string | null;
  parent_id?: string | null;
  tag_ids?: string[];
}

export interface UpdateTaskInput {
  title?: string;
  description?: string;
  status?: TaskStatus;
  priority?: TaskPriority;
  due_date?: string | null;
  tag_ids?: string[];
}

export const STATUS_LABELS: Record<TaskStatus, string> = {
  todo: 'To Do',
  in_progress: 'In Progress',
  done: 'Done',
  cancelled: 'Cancelled',
};

export const PRIORITY_LABELS: Record<TaskPriority, string> = {
  low: 'Low',
  medium: 'Medium',
  high: 'High',
  urgent: 'Urgent',
};

export const STATUS_COLORS: Record<TaskStatus, string> = {
  todo: 'bg-slate-600',
  in_progress: 'bg-blue-600',
  done: 'bg-emerald-600',
  cancelled: 'bg-red-600',
};

export const PRIORITY_COLORS: Record<TaskPriority, string> = {
  low: 'text-slate-400',
  medium: 'text-blue-400',
  high: 'text-amber-400',
  urgent: 'text-red-400',
};
