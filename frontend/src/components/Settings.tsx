import { useState, useEffect } from 'react';
import { GetConfig, UpdateConfig } from '../wailsjs/go/app/App';
import { Config } from '../types';
import './Settings.css';

export default function Settings() {
  const [config, setConfig] = useState<Config | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    loadConfig();
  }, []);

  const loadConfig = async () => {
    try {
      const cfg = await GetConfig();
      setConfig(cfg);
    } catch (err: any) {
      setError(err.toString());
    }
  };

  const handleSave = async () => {
    if (!config) return;

    setLoading(true);
    setError('');
    setSuccess('');

    try {
      await UpdateConfig({
        maxPositionSize: config.trading.maxPositionSize,
        maxDailyTrades: config.trading.maxDailyTrades,
        maxDailyLoss: config.trading.maxDailyLoss,
        minProfitPercent: config.trading.minProfitPercent,
        autoExecute: config.trading.autoExecute,
      });
      setSuccess('Settings saved successfully');
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  if (!config) return <div className="loading">Loading settings...</div>;

  return (
    <div className="settings">
      <div className="page-header">
        <h1>Settings</h1>
        <p>Configure your trading parameters</p>
      </div>

      {error && <div className="error-banner">{error}</div>}
      {success && <div className="success-banner">{success}</div>}

      <div className="settings-section">
        <h2>Trading Configuration</h2>
        <div className="settings-grid">
          <div className="setting-item">
            <label>Max Position Size (USD)</label>
            <input
              type="number"
              value={config.trading.maxPositionSize}
              onChange={(e) =>
                setConfig({
                  ...config,
                  trading: { ...config.trading, maxPositionSize: parseFloat(e.target.value) },
                })
              }
            />
          </div>
          <div className="setting-item">
            <label>Max Daily Trades</label>
            <input
              type="number"
              value={config.trading.maxDailyTrades}
              onChange={(e) =>
                setConfig({
                  ...config,
                  trading: { ...config.trading, maxDailyTrades: parseInt(e.target.value) },
                })
              }
            />
          </div>
          <div className="setting-item">
            <label>Max Daily Loss (USD)</label>
            <input
              type="number"
              value={config.trading.maxDailyLoss}
              onChange={(e) =>
                setConfig({
                  ...config,
                  trading: { ...config.trading, maxDailyLoss: parseFloat(e.target.value) },
                })
              }
            />
          </div>
          <div className="setting-item">
            <label>Min Profit Percent (%)</label>
            <input
              type="number"
              step="0.1"
              value={config.trading.minProfitPercent}
              onChange={(e) =>
                setConfig({
                  ...config,
                  trading: { ...config.trading, minProfitPercent: parseFloat(e.target.value) },
                })
              }
            />
          </div>
        </div>
        <div className="setting-item checkbox">
          <label>
            <input
              type="checkbox"
              checked={config.trading.autoExecute}
              onChange={(e) =>
                setConfig({
                  ...config,
                  trading: { ...config.trading, autoExecute: e.target.checked },
                })
              }
            />
            <span>Auto Execute Trades</span>
          </label>
          <small>⚠️  Enable automatic trade execution (use with caution)</small>
        </div>
      </div>

      <button onClick={handleSave} disabled={loading} className="btn-save">
        {loading ? 'Saving...' : 'Save Settings'}
      </button>
    </div>
  );
}
