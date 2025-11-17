// Config types
export interface Config {
  trading: {
    enabled: boolean;
    autoExecute: boolean;
    maxPositionSize: number;
    maxDailyTrades: number;
    maxDailyLoss: number;
    minProfitPercent: number;
  };
  risk: {
    maxSlippage: number;
    orderTimeout: number;
    useLimitOrders: boolean;
  };
  exchanges: {
    binance: {
      enabled: boolean;
      tradingFee: number;
    };
    bybit: {
      enabled: boolean;
      tradingFee: number;
    };
  };
  server: {
    url: string;
    apiURL: string;
  };
  storage: {
    dataDir: string;
  };
}

// Statistics types
export interface Statistics {
  totalTrades: number;
  successfulTrades: number;
  failedTrades: number;
  winRate: number;
  netProfit: number;
  avgProfit: number;
  bestTrade: number;
  worstTrade: number;
}

// Trade result types
export interface TradeResult {
  id: string;
  opportunityID: string;
  pair: string;
  buyExchange: string;
  sellExchange: string;
  buyPrice: number;
  sellPrice: number;
  amount: number;
  expectedProfit: number;
  expectedProfitPercent: number;
  actualProfit: number;
  actualProfitPercent: number;
  status: string;
  buyOrderID: string;
  sellOrderID: string;
  buyFilledAmount: number;
  sellFilledAmount: number;
  executionTime: number;
  createdAt: string;
  completedAt?: string;
}

// Arbitrage opportunity types
export interface ArbitrageOpportunity {
  id: string;
  pair: string;
  buyExchange: string;
  sellExchange: string;
  buyPrice: number;
  sellPrice: number;
  profitPercent: number;
  estimatedProfit: number;
  timestamp: string;
}

// Bot status types
export interface BotStatus {
  running: boolean;
  connected: boolean;
  message?: string;
}

// Exchange balance types
export type ExchangeBalances = Record<string, Record<string, number>>;

// Daily stats for charts
export interface DailyStat {
  date: string;
  profit: number;
  trades: number;
}
