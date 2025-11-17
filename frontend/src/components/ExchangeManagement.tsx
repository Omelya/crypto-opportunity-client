import { useState, useEffect } from 'react';
import { AddExchange, ListExchanges, RemoveExchange, ValidateExchange } from '../wailsjs/go/app/App';
import './ExchangeManagement.css';

export default function ExchangeManagement() {
  const [exchanges, setExchanges] = useState<string[]>([]);
  const [showAddForm, setShowAddForm] = useState(false);
  const [formData, setFormData] = useState({
    name: 'binance',
    apiKey: '',
    secret: '',
    passphrase: '',
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    loadExchanges();
  }, []);

  const loadExchanges = async () => {
    try {
      const list = await ListExchanges();
      setExchanges(list);
    } catch (err: any) {
      console.error('Failed to load exchanges:', err);
    }
  };

  const handleAddExchange = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    setSuccess('');

    try {
      await AddExchange(formData.name, formData.apiKey, formData.secret, formData.passphrase);
      setSuccess(`${formData.name} added successfully`);
      setFormData({ name: 'binance', apiKey: '', secret: '', passphrase: '' });
      setShowAddForm(false);
      await loadExchanges();
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  const handleRemove = async (name: string) => {
    if (!confirm(`Remove ${name}?`)) return;

    try {
      await RemoveExchange(name);
      await loadExchanges();
    } catch (err: any) {
      setError(err.toString());
    }
  };

  const handleValidate = async (name: string) => {
    setLoading(true);
    setError('');
    setSuccess('');

    try {
      const isValid = await ValidateExchange(name);
      setSuccess(isValid ? `${name} is valid` : `${name} validation failed`);
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="exchange-management">
      <div className="page-header">
        <h1>Exchange Management</h1>
        <button onClick={() => setShowAddForm(!showAddForm)} className="btn-add">
          {showAddForm ? 'Cancel' : '+ Add Exchange'}
        </button>
      </div>

      {error && <div className="error-banner">{error}</div>}
      {success && <div className="success-banner">{success}</div>}

      {showAddForm && (
        <form onSubmit={handleAddExchange} className="add-exchange-form">
          <h2>Add New Exchange</h2>
          <div className="form-group">
            <label>Exchange</label>
            <select
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
            >
              <option value="binance">Binance</option>
              <option value="bybit">Bybit</option>
            </select>
          </div>
          <div className="form-group">
            <label>API Key</label>
            <input
              type="text"
              value={formData.apiKey}
              onChange={(e) => setFormData({ ...formData, apiKey: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label>Secret Key</label>
            <input
              type="password"
              value={formData.secret}
              onChange={(e) => setFormData({ ...formData, secret: e.target.value })}
              required
            />
          </div>
          <button type="submit" disabled={loading} className="btn-submit">
            {loading ? 'Adding...' : 'Add Exchange'}
          </button>
        </form>
      )}

      <div className="exchanges-list">
        <h2>Configured Exchanges</h2>
        {exchanges.length === 0 ? (
          <p className="empty-state">No exchanges configured</p>
        ) : (
          exchanges.map((name) => (
            <div key={name} className="exchange-card">
              <div className="exchange-info">
                <h3>{name.charAt(0).toUpperCase() + name.slice(1)}</h3>
              </div>
              <div className="exchange-actions">
                <button onClick={() => handleValidate(name)} className="btn-validate">
                  Validate
                </button>
                <button onClick={() => handleRemove(name)} className="btn-remove">
                  Remove
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
