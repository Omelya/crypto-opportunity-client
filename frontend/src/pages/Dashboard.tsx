import { useState } from 'react';
import DashboardHome from '../components/DashboardHome';
import ExchangeManagement from '../components/ExchangeManagement';
import Settings from '../components/Settings';
import TradeHistory from '../components/TradeHistory';
import './Dashboard.css';

interface DashboardProps {
  onLogout: () => void;
}

type Tab = 'home' | 'exchanges' | 'history' | 'settings';

export default function Dashboard({ onLogout }: DashboardProps) {
  const [activeTab, setActiveTab] = useState<Tab>('home');

  const renderContent = () => {
    switch (activeTab) {
      case 'home':
        return <DashboardHome />;
      case 'exchanges':
        return <ExchangeManagement />;
      case 'history':
        return <TradeHistory />;
      case 'settings':
        return <Settings />;
      default:
        return <DashboardHome />;
    }
  };

  return (
    <div className="dashboard">
      <aside className="sidebar">
        <div className="sidebar-header">
          <h2>Premium Trading</h2>
          <p>v1.0.0</p>
        </div>

        <nav className="sidebar-nav">
          <button
            className={`nav-item ${activeTab === 'home' ? 'active' : ''}`}
            onClick={() => setActiveTab('home')}
          >
            <span className="icon">📊</span>
            <span>Dashboard</span>
          </button>

          <button
            className={`nav-item ${activeTab === 'exchanges' ? 'active' : ''}`}
            onClick={() => setActiveTab('exchanges')}
          >
            <span className="icon">🔑</span>
            <span>Exchanges</span>
          </button>

          <button
            className={`nav-item ${activeTab === 'history' ? 'active' : ''}`}
            onClick={() => setActiveTab('history')}
          >
            <span className="icon">📜</span>
            <span>Trade History</span>
          </button>

          <button
            className={`nav-item ${activeTab === 'settings' ? 'active' : ''}`}
            onClick={() => setActiveTab('settings')}
          >
            <span className="icon">⚙️</span>
            <span>Settings</span>
          </button>
        </nav>

        <div className="sidebar-footer">
          <button className="logout-btn" onClick={onLogout}>
            <span className="icon">🚪</span>
            <span>Logout</span>
          </button>
        </div>
      </aside>

      <main className="main-content">
        {renderContent()}
      </main>
    </div>
  );
}
