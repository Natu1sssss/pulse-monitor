import { ReactNode } from 'react';
import { NavLink } from 'react-router-dom';
import { useWebSocket } from '../hooks/useWebSocket';
import { useFiringAlerts } from '../hooks/useAlerts';
import clsx from 'clsx';

interface LayoutProps {
  children: ReactNode;
}

export function Layout({ children }: LayoutProps) {
  const { isConnected } = useWebSocket();
  const { data: firingAlerts } = useFiringAlerts();

  const navItems = [
    { to: '/', label: 'Dashboard' },
    { to: '/services', label: 'Services' },
    { to: '/alerts', label: 'Alerts', badge: firingAlerts?.length },
  ];

  return (
    <div className="app">
      <header className="header">
        <div className="header-content">
          <div className="logo">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M22 12h-4l-3 9L9 3l-3 9H2" />
            </svg>
            <span>Pulse</span>
          </div>

          <nav className="nav">
            {navItems.map(({ to, label, badge }) => (
              <NavLink
                key={to}
                to={to}
                className={({ isActive }) => clsx('nav-link', isActive && 'active')}
              >
                {label}
                {badge !== undefined && badge > 0 && (
                  <span className="badge">{badge}</span>
                )}
              </NavLink>
            ))}
          </nav>

          <div className="status">
            <span className={clsx('status-dot', isConnected ? 'connected' : 'disconnected')} />
            <span className="status-text">{isConnected ? 'Live' : 'Offline'}</span>
          </div>
        </div>
      </header>

      <main className="main">
        {children}
      </main>
    </div>
  );
}
