import { useState, useEffect } from 'react';
import { GetBotStatus, StartBot, StopBot, GetStatistics, GetExchangeBalances } from '../wailsjs/go/app/App';
import { BotStatus, Statistics, ExchangeBalances } from '../types';
import './DashboardHome.css';

export default function DashboardHome() {
  const [botStatus, setBotStatus] = useState<BotStatus>({ running: false, connected: false });
  const [statistics, setStatistics] = useState<Statistics | null>(null);
  const [balances, setBalances] = useState<ExchangeBalances>({});
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    loadData();
    const interval = setInterval(loadData, 5000); // Update every 5 seconds
    return () => clearInterval(interval);
  }, []);

  const loadData = async () => {
    try {
      const [status, stats, bal] = await Promise.all([
        GetBotStatus(),
        GetStatistics('all'),
        GetExchangeBalances().catch(() => ({})),
      ]);
      setBotStatus(status);
      setStatistics(stats);
      setBalances(bal);
    } catch (err: any) {
      console.error('Failed to load data:', err);
    }
  };

  const handleStartBot = async () => {
    setLoading(true);
    setError('');
    try {
      await StartBot();
      await loadData();
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  const handleStopBot = async () => {
    setLoading(true);
    setError('');
    try {
      await StopBot();
      await loadData();
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="dashboard-home">
      <div className="page-header">
        <h1>Trading Dashboard</h1>
        <p>Monitor your arbitrage trading activity</p>
      </div>

      {error && (
        <div className="error-banner">
          {error}
        </div>
      )}

      <div className="bot-control-card">
        <div className="bot-status">
          <div className="status-indicator">
            <span className={`status-dot ${botStatus.running ? 'active' : 'inactive'}`}></span>
            <div>
              <h3>Bot Status</h3>
              <p>{botStatus.running ? 'Running' : 'Stopped'}</p>
            </div>
          </div>
          {botStatus.running && (
            <div className="connection-status">
              <span className={`status-dot ${botStatus.connected ? 'active' : 'inactive'}`}></span>
              <span>{botStatus.connected ? 'Connected to server' : 'Disconnected'}</span>
            </div>
          )}
        </div>

        <div className="bot-actions">
          {botStatus.running ? (
            <button
              onClick={handleStopBot}
              disabled={loading}
              className="btn-stop"
            >
              {loading ? 'Stopping...' : 'Stop Bot'}
            </button>
          ) : (
            <button
              onClick={handleStartBot}
              disabled={loading}
              className="btn-start"
            >
              {loading ? 'Starting...' : 'Start Bot'}
            </button>
          )}
        </div>
      </div>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-icon">📊</div>
          <div className="stat-content">
            <div className="stat-label">Total Trades</div>
            <div className="stat-value">{statistics?.totalTrades || 0}</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon">✅</div>
          <div className="stat-content">
            <div className="stat-label">Win Rate</div>
            <div className="stat-value">{statistics?.winRate.toFixed(1) || 0}%</div>
          </div>
        </div>

        <div className="stat-card success">
          <div className="stat-icon">💰</div>
          <div className="stat-content">
            <div className="stat-label">Net Profit</div>
            <div className="stat-value">${statistics?.netProfit.toFixed(2) || '0.00'}</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon">📈</div>
          <div className="stat-content">
            <div className="stat-label">Avg Profit</div>
            <div className="stat-value">${statistics?.avgProfit.toFixed(2) || '0.00'}</div>
          </div>
        </div>
      </div>

      {Object.keys(balances).length > 0 && (
        <div className="balances-section">
          <h2>Exchange Balances</h2>
          <div className="balances-grid">
            {Object.entries(balances).map(([exchange, assets]) => (
              <div key={exchange} className="balance-card">
                <h3>{exchange.charAt(0).toUpperCase() + exchange.slice(1)}</h3>
                <div className="assets-list">
                  {Object.entries(assets)
                    .filter(([_, amount]) => amount > 0)
                    .map(([asset, amount]) => (
                      <div key={asset} className="asset-item">
                        <span className="asset-name">{asset}</span>
                        <span className="asset-amount">{amount.toFixed(8)}</span>
                      </div>
                    ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
