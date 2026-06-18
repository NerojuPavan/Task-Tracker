import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { FilterBar, filtersFromParams } from '../components/FilterBar';
import { TaskDetail } from '../components/TaskDetail';
import { TaskForm } from '../components/TaskForm';
import { TaskList } from '../components/TaskList';
import { useCreateTask, useDeleteTask, useTasks } from '../hooks/useTasks';
import type { CreateTaskInput, Task } from '../types';

export function TasksPage() {
  const [params] = useSearchParams();
  const filters = filtersFromParams(params);
  const { data: tasks = [], isLoading } = useTasks(filters);
  const createTask = useCreateTask();
  const deleteTask = useDeleteTask();

  const [showForm, setShowForm] = useState(false);
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const handleCreate = (data: CreateTaskInput | import('../types').UpdateTaskInput) => {
    createTask.mutate(data as CreateTaskInput, { onSuccess: () => setShowForm(false) });
  };

  const handleDelete = (task: Task) => {
    const msg = task.subtask_total
      ? `Delete "${task.title}" and ${task.subtask_total} subtask(s)?`
      : `Delete "${task.title}"?`;
    if (confirm(msg)) {
      deleteTask.mutate(task.id);
    }
  };

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-4">Tasks</h1>
      <FilterBar onNewTask={() => setShowForm(true)} />

      {showForm && (
        <div className="mb-6 p-4 bg-slate-900 border border-slate-800 rounded-lg">
          <h2 className="font-medium mb-3">New Task</h2>
          <TaskForm
            onSubmit={handleCreate}
            onCancel={() => setShowForm(false)}
            loading={createTask.isPending}
          />
        </div>
      )}

      <TaskList
        tasks={tasks}
        loading={isLoading}
        onSelect={(t) => setSelectedId(t.id)}
        onDelete={handleDelete}
      />

      <TaskDetail taskId={selectedId} onClose={() => setSelectedId(null)} />
    </div>
  );
}
