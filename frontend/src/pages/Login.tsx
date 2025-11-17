import { useState } from 'react';
import { Login as LoginAPI, VerifyLogin, InitConfig } from '../wailsjs/go/app/App';
import './Login.css';

interface LoginProps {
  onLoginSuccess: () => void;
}

export default function Login({ onLoginSuccess }: LoginProps) {
  const [telegramID, setTelegramID] = useState('');
  const [code, setCode] = useState('');
  const [step, setStep] = useState<'init' | 'input' | 'verify'>('init');
  const [authCode, setAuthCode] = useState('');
  const [expiresAt, setExpiresAt] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleInitConfig = async () => {
    setLoading(true);
    setError('');
    try {
      await InitConfig();
      setMessage('Configuration initialized successfully');
      setStep('input');
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const id = parseInt(telegramID);
      if (isNaN(id)) {
        throw new Error('Invalid Telegram ID');
      }

      const response = await LoginAPI(id);
      setAuthCode(response.code);
      setExpiresAt(response.expiresAt);
      setMessage(response.message);
      setStep('verify');
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const id = parseInt(telegramID);
      await VerifyLogin(id, code);
      onLoginSuccess();
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-page">
      <div className="login-container">
        <div className="login-header">
          <h1>Premium Trading Client</h1>
          <p>Automated crypto arbitrage trading</p>
        </div>

        {step === 'init' && (
          <div className="login-form">
            <div className="welcome-message">
              <h2>Welcome!</h2>
              <p>Before logging in, we need to initialize your configuration.</p>
            </div>
            <button
              onClick={handleInitConfig}
              disabled={loading}
              className="btn-primary"
            >
              {loading ? 'Initializing...' : 'Initialize Configuration'}
            </button>
            <button
              onClick={() => setStep('input')}
              className="btn-secondary"
            >
              Skip (Already initialized)
            </button>
          </div>
        )}

        {step === 'input' && (
          <form onSubmit={handleLogin} className="login-form">
            <div className="form-group">
              <label htmlFor="telegram-id">Telegram ID</label>
              <input
                id="telegram-id"
                type="text"
                value={telegramID}
                onChange={(e) => setTelegramID(e.target.value)}
                placeholder="Enter your Telegram ID"
                required
                disabled={loading}
              />
              <small>You can get your Telegram ID from @userinfobot</small>
            </div>

            <button
              type="submit"
              disabled={loading || !telegramID}
              className="btn-primary"
            >
              {loading ? 'Requesting...' : 'Login with Telegram'}
            </button>
          </form>
        )}

        {step === 'verify' && (
          <form onSubmit={handleVerify} className="login-form">
            <div className="auth-code-display">
              <h3>Authentication Code</h3>
              <div className="code">{authCode}</div>
              <p className="expires">Expires at: {expiresAt}</p>
              <p className="instruction">{message}</p>
            </div>

            <div className="form-group">
              <label htmlFor="verify-code">Verification Code</label>
              <input
                id="verify-code"
                type="text"
                value={code}
                onChange={(e) => setCode(e.target.value)}
                placeholder="Enter code from Telegram bot"
                required
                disabled={loading}
              />
            </div>

            <button
              type="submit"
              disabled={loading || !code}
              className="btn-primary"
            >
              {loading ? 'Verifying...' : 'Verify & Login'}
            </button>

            <button
              type="button"
              onClick={() => setStep('input')}
              className="btn-secondary"
              disabled={loading}
            >
              Back
            </button>
          </form>
        )}

        {error && (
          <div className="error-message">
            {error}
          </div>
        )}

        {message && step !== 'verify' && (
          <div className="success-message">
            {message}
          </div>
        )}
      </div>
    </div>
  );
}
