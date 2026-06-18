import {
  DndContext,
  DragOverlay,
  PointerSensor,
  useSensor,
  useSensors,
  closestCorners,
  useDroppable,
  type DragEndEvent,
  type DragStartEvent,
} from '@dnd-kit/core';
import { SortableContext, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { useState } from 'react';
import { useReorderTask, useTasks } from '../hooks/useTasks';
import type { Task, TaskStatus } from '../types';
import { PRIORITY_COLORS, STATUS_LABELS } from '../types';
import { dueDateClass, formatDueDate } from '../utils/dates';

const COLUMNS: TaskStatus[] = ['todo', 'in_progress', 'done', 'cancelled'];

const COLUMN_COLORS: Record<TaskStatus, string> = {
  todo: 'border-slate-600',
  in_progress: 'border-blue-600',
  done: 'border-emerald-600',
  cancelled: 'border-red-600',
};

interface TaskBoardProps {
  onSelectTask: (task: Task) => void;
}

export function TaskBoard({ onSelectTask }: TaskBoardProps) {
  const { data: tasks = [], isLoading } = useTasks({ parent: 'top_level' });
  const reorder = useReorderTask();
  const [activeTask, setActiveTask] = useState<Task | null>(null);

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 8 } })
  );

  const tasksByStatus = COLUMNS.reduce(
    (acc, status) => {
      acc[status] = tasks.filter((t) => t.status === status).sort((a, b) => a.position - b.position);
      return acc;
    },
    {} as Record<TaskStatus, Task[]>
  );

  const handleDragStart = (event: DragStartEvent) => {
    const task = tasks.find((t) => t.id === event.active.id);
    setActiveTask(task || null);
  };

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveTask(null);
    const { active, over } = event;
    if (!over) return;

    const taskId = active.id as string;
    const task = tasks.find((t) => t.id === taskId);
    if (!task) return;

    const overId = over.id as string;
    let newStatus = task.status;
    let newPosition = task.position;

    if (COLUMNS.includes(overId as TaskStatus)) {
      newStatus = overId as TaskStatus;
      newPosition = tasksByStatus[newStatus].length;
    } else {
      const overTask = tasks.find((t) => t.id === overId);
      if (overTask) {
        newStatus = overTask.status;
        newPosition = overTask.position;
      }
    }

    if (newStatus !== task.status || newPosition !== task.position) {
      reorder.mutate({ id: taskId, data: { status: newStatus, position: newPosition } });
    }
  };

  if (isLoading) {
    return (
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {COLUMNS.map((s) => (
          <div key={s} className="h-64 bg-slate-900 rounded-lg animate-pulse" />
        ))}
      </div>
    );
  }

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCorners}
      onDragStart={handleDragStart}
      onDragEnd={handleDragEnd}
    >
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {COLUMNS.map((status) => (
          <BoardColumn
            key={status}
            status={status}
            tasks={tasksByStatus[status]}
            onSelectTask={onSelectTask}
          />
        ))}
      </div>
      <DragOverlay>
        {activeTask ? <BoardCard task={activeTask} onClick={() => {}} isDragging /> : null}
      </DragOverlay>
    </DndContext>
  );
}

function BoardColumn({
  status,
  tasks,
  onSelectTask,
}: {
  status: TaskStatus;
  tasks: Task[];
  onSelectTask: (task: Task) => void;
}) {
  const { setNodeRef, isOver } = useDroppable({ id: status });

  return (
    <div
      ref={setNodeRef}
      className={`bg-slate-900/50 border-t-2 ${COLUMN_COLORS[status]} rounded-lg flex flex-col min-h-[400px] ${
        isOver ? 'ring-2 ring-indigo-500/50' : ''
      }`}
    >
      <div className="p-3 border-b border-slate-800">
        <h3 className="font-medium text-sm">
          {STATUS_LABELS[status]}
          <span className="ml-2 text-slate-500">{tasks.length}</span>
        </h3>
      </div>
      <SortableContext items={tasks.map((t) => t.id)} strategy={verticalListSortingStrategy}>
        <div className="flex-1 p-2 space-y-2 overflow-y-auto min-h-[100px]">
          {tasks.map((task) => (
            <SortableTaskCard key={task.id} task={task} onSelect={() => onSelectTask(task)} />
          ))}
        </div>
      </SortableContext>
    </div>
  );
}

function SortableTaskCard({ task, onSelect }: { task: Task; onSelect: () => void }) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: task.id,
  });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  };

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <BoardCard task={task} onClick={onSelect} />
    </div>
  );
}

function BoardCard({
  task,
  onClick,
  isDragging,
}: {
  task: Task;
  onClick: () => void;
  isDragging?: boolean;
}) {
  return (
    <div
      onClick={onClick}
      className={`p-3 bg-slate-800 border border-slate-700 rounded-lg cursor-pointer hover:border-indigo-600/50 ${
        isDragging ? 'shadow-lg ring-2 ring-indigo-500' : ''
      }`}
    >
      <p className="text-sm font-medium">{task.title}</p>
      <div className="flex items-center gap-2 mt-2 flex-wrap">
        <span className={`text-xs ${PRIORITY_COLORS[task.priority]}`}>{task.priority}</span>
        {task.due_date && (
          <span className={`text-xs ${dueDateClass(task.due_date, task.status)}`}>
            {formatDueDate(task.due_date)}
          </span>
        )}
        {(task.subtask_total ?? 0) > 0 && (
          <span className="text-xs text-slate-500">
            {task.subtask_done}/{task.subtask_total}
          </span>
        )}
      </div>
    </div>
  );
}
