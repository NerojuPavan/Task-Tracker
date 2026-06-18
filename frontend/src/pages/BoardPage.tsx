import { useState } from 'react';
import { TaskBoard } from '../components/TaskBoard';
import { TaskDetail } from '../components/TaskDetail';
import type { Task } from '../types';

export function BoardPage() {
  const [selectedId, setSelectedId] = useState<string | null>(null);

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-4">Board</h1>
      <p className="text-sm text-slate-400 mb-6">Drag tasks between columns to update status</p>
      <TaskBoard onSelectTask={(t: Task) => setSelectedId(t.id)} />
      <TaskDetail taskId={selectedId} onClose={() => setSelectedId(null)} />
    </div>
  );
}
