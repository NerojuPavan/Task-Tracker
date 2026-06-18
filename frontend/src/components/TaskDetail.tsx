import { useState } from 'react';
import { useCreateTask, useDeleteTask, useTask, useUpdateTask } from '../hooks/useTasks';
import type { CreateTaskInput, Task, UpdateTaskInput } from '../types';
import { STATUS_LABELS } from '../types';
import { formatRelative } from '../utils/dates';
import { TaskForm } from './TaskForm';

interface TaskDetailProps {
  taskId: string | null;
  onClose: () => void;
}

export function TaskDetail({ taskId, onClose }: TaskDetailProps) {
  const { data: task, isLoading } = useTask(taskId);
  const updateTask = useUpdateTask();
  const deleteTask = useDeleteTask();
  const createTask = useCreateTask();
  const [showSubtaskForm, setShowSubtaskForm] = useState(false);

  if (!taskId) return null;

  if (isLoading || !task) {
    return (
      <aside className="fixed inset-y-0 right-0 w-full max-w-md bg-slate-900 border-l border-slate-800 z-50 p-6">
        <div className="animate-pulse space-y-4">
          <div className="h-6 bg-slate-800 rounded w-3/4" />
          <div className="h-32 bg-slate-800 rounded" />
        </div>
      </aside>
    );
  }

  const handleUpdate = (data: CreateTaskInput | UpdateTaskInput) => {
    updateTask.mutate({ id: task.id, data: data as UpdateTaskInput }, { onSuccess: onClose });
  };

  const handleDelete = () => {
    const msg = task.subtask_total
      ? `Delete "${task.title}" and ${task.subtask_total} subtask(s)?`
      : `Delete "${task.title}"?`;
    if (confirm(msg)) {
      deleteTask.mutate(task.id, { onSuccess: onClose });
    }
  };

  const handleAddSubtask = (data: CreateTaskInput | UpdateTaskInput) => {
    createTask.mutate(
      { ...(data as CreateTaskInput), parent_id: task.id },
      { onSuccess: () => setShowSubtaskForm(false) }
    );
  };

  return (
    <>
      <div className="fixed inset-0 bg-black/50 z-40" onClick={onClose} />
      <aside className="fixed inset-y-0 right-0 w-full max-w-md bg-slate-900 border-l border-slate-800 z-50 overflow-y-auto">
        <div className="p-6">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-semibold">Edit Task</h2>
            <button onClick={onClose} className="text-slate-400 hover:text-white">✕</button>
          </div>

          <div className="text-xs text-slate-500 mb-4 space-y-1">
            <p>Created {formatRelative(task.created_at)}</p>
            <p>Updated {formatRelative(task.updated_at)}</p>
            {task.completed_at && <p>Completed {formatRelative(task.completed_at)}</p>}
          </div>

          <TaskForm
            task={task}
            onSubmit={handleUpdate}
            onCancel={onClose}
            loading={updateTask.isPending}
          />

          <div className="mt-6 pt-6 border-t border-slate-800">
            <div className="flex items-center justify-between mb-3">
              <h3 className="font-medium">Subtasks</h3>
              {!task.parent_id && (
                <button
                  onClick={() => setShowSubtaskForm(!showSubtaskForm)}
                  className="text-sm text-indigo-400 hover:text-indigo-300"
                >
                  + Add subtask
                </button>
              )}
            </div>

            {showSubtaskForm && (
              <div className="mb-4 p-3 bg-slate-950 rounded-lg">
                <TaskForm
                  onSubmit={handleAddSubtask}
                  onCancel={() => setShowSubtaskForm(false)}
                  loading={createTask.isPending}
                />
              </div>
            )}

            {task.subtasks && task.subtasks.length > 0 ? (
              <ul className="space-y-2">
                {task.subtasks.map((st) => (
                  <SubtaskItem key={st.id} subtask={st} />
                ))}
              </ul>
            ) : (
              <p className="text-sm text-slate-500">No subtasks yet</p>
            )}
          </div>

          <button
            onClick={handleDelete}
            className="mt-6 w-full py-2 text-sm text-red-400 border border-red-900/50 rounded-lg hover:bg-red-950/30"
          >
            Delete task
          </button>
        </div>
      </aside>
    </>
  );
}

function SubtaskItem({ subtask }: { subtask: Task }) {
  const updateTask = useUpdateTask();

  const toggleDone = () => {
    updateTask.mutate({
      id: subtask.id,
      data: { status: subtask.status === 'done' ? 'todo' : 'done' },
    });
  };

  return (
    <li className="flex items-center gap-2 p-2 rounded hover:bg-slate-800/50">
      <input
        type="checkbox"
        checked={subtask.status === 'done'}
        onChange={toggleDone}
        className="rounded"
      />
      <span className={`flex-1 text-sm ${subtask.status === 'done' ? 'line-through text-slate-500' : ''}`}>
        {subtask.title}
      </span>
      <span className="text-xs text-slate-500">{STATUS_LABELS[subtask.status]}</span>
    </li>
  );
}
