import { useState } from 'react';
import type { Task } from '../types';
import {
  PRIORITY_COLORS,
  PRIORITY_LABELS,
  STATUS_COLORS,
  STATUS_LABELS,
} from '../types';
import { dueDateClass, formatDueDate, formatRelative } from '../utils/dates';
import { TagList } from './TagPicker';

interface TaskListProps {
  tasks: Task[];
  loading?: boolean;
  onSelect: (task: Task) => void;
  onDelete: (task: Task) => void;
}

export function TaskList({ tasks, loading, onSelect, onDelete }: TaskListProps) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set());

  if (loading) {
    return (
      <div className="space-y-2">
        {[1, 2, 3].map((i) => (
          <div key={i} className="h-20 bg-slate-900 rounded-lg animate-pulse" />
        ))}
      </div>
    );
  }

  if (tasks.length === 0) {
    return (
      <div className="text-center py-16 border border-dashed border-slate-700 rounded-xl">
        <p className="text-slate-400 mb-2">No tasks found</p>
        <p className="text-sm text-slate-500">Create your first task or adjust filters</p>
      </div>
    );
  }

  const toggleExpand = (id: string) => {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  return (
    <div className="space-y-2">
      {tasks.map((task) => (
        <TaskCard
          key={task.id}
          task={task}
          expanded={expanded.has(task.id)}
          onToggleExpand={() => toggleExpand(task.id)}
          onSelect={() => onSelect(task)}
          onDelete={() => onDelete(task)}
        />
      ))}
    </div>
  );
}

function TaskCard({
  task,
  expanded,
  onToggleExpand,
  onSelect,
  onDelete,
}: {
  task: Task;
  expanded: boolean;
  onToggleExpand: () => void;
  onSelect: () => void;
  onDelete: () => void;
}) {
  const hasSubtasks = (task.subtask_total ?? 0) > 0;

  return (
    <div className="bg-slate-900 border border-slate-800 rounded-lg overflow-hidden">
      <div className="flex items-start gap-3 p-4">
        {hasSubtasks && (
          <button
            onClick={onToggleExpand}
            className="mt-1 text-slate-500 hover:text-slate-300 w-5"
          >
            {expanded ? '▼' : '▶'}
          </button>
        )}
        <div className="flex-1 min-w-0 cursor-pointer" onClick={onSelect}>
          <div className="flex items-center gap-2 flex-wrap">
            <h3 className="font-medium text-slate-100">{task.title}</h3>
            <span className={`text-xs px-2 py-0.5 rounded ${STATUS_COLORS[task.status]} text-white`}>
              {STATUS_LABELS[task.status]}
            </span>
            <span className={`text-xs ${PRIORITY_COLORS[task.priority]}`}>
              {PRIORITY_LABELS[task.priority]}
            </span>
          </div>
          {task.description && (
            <p className="text-sm text-slate-400 mt-1 line-clamp-2">{task.description}</p>
          )}
          <div className="flex items-center gap-3 mt-2 flex-wrap">
            <TagList tags={task.tags || []} />
            {task.due_date && (
              <span className={`text-xs ${dueDateClass(task.due_date, task.status)}`}>
                {formatDueDate(task.due_date)}
              </span>
            )}
            {hasSubtasks && (
              <span className="text-xs text-slate-500">
                {task.subtask_done}/{task.subtask_total} subtasks
              </span>
            )}
            <span className="text-xs text-slate-600">Updated {formatRelative(task.updated_at)}</span>
          </div>
        </div>
        <button
          onClick={(e) => { e.stopPropagation(); onDelete(); }}
          className="text-slate-500 hover:text-red-400 p-1"
          title="Delete"
        >
          ✕
        </button>
      </div>

      {expanded && task.subtasks && task.subtasks.length > 0 && (
        <div className="border-t border-slate-800 bg-slate-950/50 px-4 py-2 space-y-1">
          {task.subtasks.map((st) => (
            <div
              key={st.id}
              className="flex items-center gap-2 py-2 px-3 rounded hover:bg-slate-800/50 cursor-pointer"
              onClick={onSelect}
            >
              <span className={`w-2 h-2 rounded-full ${STATUS_COLORS[st.status]}`} />
              <span className={`text-sm ${st.status === 'done' ? 'line-through text-slate-500' : ''}`}>
                {st.title}
              </span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
