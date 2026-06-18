import { formatDistanceToNow, isPast, isToday, parseISO } from 'date-fns';

export function formatRelative(dateStr: string): string {
  return formatDistanceToNow(parseISO(dateStr), { addSuffix: true });
}

export function formatDueDate(dateStr: string | null | undefined): string {
  if (!dateStr) return '';
  const d = parseISO(dateStr);
  if (isToday(d)) return 'Due today';
  if (isPast(d)) return 'Overdue';
  return formatDistanceToNow(d, { addSuffix: true });
}

export function dueDateClass(dateStr: string | null | undefined, status: string): string {
  if (!dateStr || status === 'done' || status === 'cancelled') return 'text-slate-400';
  const d = parseISO(dateStr);
  if (isPast(d) && !isToday(d)) return 'text-red-400';
  if (isToday(d)) return 'text-amber-400';
  return 'text-slate-400';
}

export function toDateInputValue(dateStr: string | null | undefined): string {
  if (!dateStr) return '';
  return dateStr.slice(0, 10);
}

export function fromDateInputValue(value: string): string | null {
  if (!value) return null;
  return new Date(value + 'T12:00:00').toISOString();
}
