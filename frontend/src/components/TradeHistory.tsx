import { useState, useEffect } from 'react';
import { GetTradeHistory } from '../wailsjs/go/app/App';
import { TradeResult } from '../types';
import './TradeHistory.css';

export default function TradeHistory() {
  const [trades, setTrades] = useState<TradeResult[]>([]);
  const [limit, setLimit] = useState(20);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadTrades();
  }, [limit]);

  const loadTrades = async () => {
    setLoading(true);
    try {
      const history = await GetTradeHistory(limit);
      setTrades(history || []);
    } catch (err: any) {
      console.error('Failed to load trade history:', err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="trade-history">
      <div className="page-header">
        <h1>Trade History</h1>
        <select value={limit} onChange={(e) => setLimit(parseInt(e.target.value))}>
          <option value="10">Last 10</option>
          <option value="20">Last 20</option>
          <option value="50">Last 50</option>
          <option value="100">Last 100</option>
        </select>
      </div>

      {loading ? (
        <div className="loading">Loading trades...</div>
      ) : trades.length === 0 ? (
        <div className="empty-state">No trades found</div>
      ) : (
        <div className="trades-list">
          {trades.map((trade) => (
            <div key={trade.id} className={`trade-card ${trade.status}`}>
              <div className="trade-header">
                <div className="trade-pair">{trade.pair}</div>
                <div className={`trade-profit ${trade.actualProfit >= 0 ? 'positive' : 'negative'}`}>
                  ${trade.actualProfit.toFixed(2)} ({trade.actualProfitPercent.toFixed(2)}%)
                </div>
              </div>
              <div className="trade-details">
                <div className="detail-row">
                  <span>Buy on {trade.buyExchange}:</span>
                  <span>${trade.buyPrice.toFixed(4)}</span>
                </div>
                <div className="detail-row">
                  <span>Sell on {trade.sellExchange}:</span>
                  <span>${trade.sellPrice.toFixed(4)}</span>
                </div>
                <div className="detail-row">
                  <span>Amount:</span>
                  <span>{trade.amount.toFixed(8)}</span>
                </div>
                <div className="detail-row">
                  <span>Execution Time:</span>
                  <span>{trade.executionTime}s</span>
                </div>
              </div>
              <div className="trade-footer">
                <span className="trade-status">{trade.status}</span>
                <span className="trade-time">{new Date(trade.createdAt).toLocaleString()}</span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
