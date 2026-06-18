import { Link, useLocation } from 'react-router-dom';
import { NotificationBell } from './NotificationBell';

const nav = [
  { to: '/', label: 'Tasks' },
  { to: '/board', label: 'Board' },
  { to: '/dashboard', label: 'Analytics' },
  { to: '/tags', label: 'Tags' },
];

export function Layout({ children }: { children: React.ReactNode }) {
  const location = useLocation();

  return (
    <div className="min-h-screen flex flex-col">
      <header className="border-b border-slate-800 bg-slate-900/80 backdrop-blur sticky top-0 z-50">
        <div className="max-w-7xl mx-auto px-4 h-14 flex items-center justify-between">
          <div className="flex items-center gap-8">
            <Link to="/" className="text-lg font-semibold text-indigo-400">
              TaskTracker
            </Link>
            <nav className="flex gap-1">
              {nav.map(({ to, label }) => (
                <Link
                  key={to}
                  to={to}
                  className={`px-3 py-1.5 rounded-md text-sm transition-colors ${
                    location.pathname === to
                      ? 'bg-indigo-600/20 text-indigo-300'
                      : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800'
                  }`}
                >
                  {label}
                </Link>
              ))}
            </nav>
          </div>
          <NotificationBell />
        </div>
      </header>
      <main className="flex-1 max-w-7xl w-full mx-auto px-4 py-6">{children}</main>
    </div>
  );
}
