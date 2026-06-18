import { useState } from 'react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Line,
  LineChart,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { useAnalytics } from '../hooks/useAnalytics';
import { STATUS_LABELS } from '../types';

const STATUS_CHART_COLORS: Record<string, string> = {
  todo: '#64748b',
  in_progress: '#2563eb',
  done: '#059669',
  cancelled: '#dc2626',
};

const PRIORITY_CHART_COLORS: Record<string, string> = {
  low: '#64748b',
  medium: '#6366f1',
  high: '#f59e0b',
  urgent: '#ef4444',
};

export function DashboardCharts() {
  const [period, setPeriod] = useState('30d');
  const { data, isLoading } = useAnalytics(period);

  if (isLoading || !data) {
    return (
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {[1, 2, 3, 4].map((i) => (
          <div key={i} className="h-32 bg-slate-900 rounded-lg animate-pulse" />
        ))}
      </div>
    );
  }

  const statusData = data.by_status.map((s) => ({
    name: STATUS_LABELS[s.status] || s.status,
    value: s.count,
    status: s.status,
  }));

  const priorityData = data.by_priority.map((p) => ({
    name: p.priority,
    count: p.count,
    priority: p.priority,
  }));

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Analytics</h1>
        <select
          value={period}
          onChange={(e) => setPeriod(e.target.value)}
          className="px-3 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm"
        >
          <option value="7d">Last 7 days</option>
          <option value="30d">Last 30 days</option>
          <option value="90d">Last 90 days</option>
        </select>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <StatCard label="Total tasks" value={data.total_tasks} />
        <StatCard label="Open tasks" value={data.open_tasks} />
        <StatCard label="Overdue" value={data.overdue_count} accent="text-red-400" />
        <StatCard label="Due soon" value={data.due_soon_count} accent="text-amber-400" />
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <StatCard
          label="Completion rate"
          value={`${data.completion_rate.toFixed(1)}%`}
          subtitle={`Period: ${data.period}`}
        />
        <StatCard
          label="Avg cycle time"
          value={data.avg_cycle_time_days != null ? `${data.avg_cycle_time_days.toFixed(1)} days` : '—'}
        />
        <StatCard
          label="Subtask progress"
          value={
            data.avg_subtask_progress != null
              ? `${data.avg_subtask_progress.toFixed(0)}%`
              : '—'
          }
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <ChartCard title="Tasks by status">
          {statusData.length > 0 ? (
            <ResponsiveContainer width="100%" height={250}>
              <PieChart>
                <Pie data={statusData} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80} label>
                  {statusData.map((entry) => (
                    <Cell key={entry.status} fill={STATUS_CHART_COLORS[entry.status] || '#6366f1'} />
                  ))}
                </Pie>
                <Tooltip contentStyle={{ background: '#1e293b', border: '1px solid #334155' }} />
              </PieChart>
            </ResponsiveContainer>
          ) : (
            <EmptyChart />
          )}
        </ChartCard>

        <ChartCard title="Open tasks by priority">
          {priorityData.length > 0 ? (
            <ResponsiveContainer width="100%" height={250}>
              <BarChart data={priorityData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="name" stroke="#94a3b8" />
                <YAxis stroke="#94a3b8" />
                <Tooltip contentStyle={{ background: '#1e293b', border: '1px solid #334155' }} />
                <Bar dataKey="count" radius={[4, 4, 0, 0]}>
                  {priorityData.map((entry) => (
                    <Cell key={entry.priority} fill={PRIORITY_CHART_COLORS[entry.priority] || '#6366f1'} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          ) : (
            <EmptyChart />
          )}
        </ChartCard>
      </div>

      <ChartCard title="Completed over time">
        {data.completed_over_time.length > 0 ? (
          <ResponsiveContainer width="100%" height={250}>
            <LineChart data={data.completed_over_time}>
              <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
              <XAxis dataKey="date" stroke="#94a3b8" tickFormatter={(d) => d.slice(5)} />
              <YAxis stroke="#94a3b8" />
              <Tooltip contentStyle={{ background: '#1e293b', border: '1px solid #334155' }} />
              <Line type="monotone" dataKey="count" stroke="#6366f1" strokeWidth={2} dot={{ fill: '#6366f1' }} />
            </LineChart>
          </ResponsiveContainer>
        ) : (
          <EmptyChart />
        )}
      </ChartCard>

      {data.by_tag.length > 0 && (
        <ChartCard title="Open tasks by tag">
          <div className="space-y-2">
            {data.by_tag.map((t) => (
              <div key={t.tag_id} className="flex items-center gap-3">
                <span
                  className="w-3 h-3 rounded-full shrink-0"
                  style={{ backgroundColor: t.color }}
                />
                <span className="flex-1 text-sm">{t.name}</span>
                <span className="text-sm text-slate-400">{t.count}</span>
              </div>
            ))}
          </div>
        </ChartCard>
      )}
    </div>
  );
}

function StatCard({
  label,
  value,
  subtitle,
  accent,
}: {
  label: string;
  value: string | number;
  subtitle?: string;
  accent?: string;
}) {
  return (
    <div className="bg-slate-900 border border-slate-800 rounded-lg p-4">
      <p className="text-sm text-slate-400">{label}</p>
      <p className={`text-2xl font-semibold mt-1 ${accent || ''}`}>{value}</p>
      {subtitle && <p className="text-xs text-slate-500 mt-1">{subtitle}</p>}
    </div>
  );
}

function ChartCard({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="bg-slate-900 border border-slate-800 rounded-lg p-4">
      <h3 className="font-medium mb-4">{title}</h3>
      {children}
    </div>
  );
}

function EmptyChart() {
  return <p className="text-sm text-slate-500 text-center py-12">No data yet</p>;
}
