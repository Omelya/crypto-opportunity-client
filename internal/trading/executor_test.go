package trading

import (
	"testing"
)

func TestExecutor_ParseSymbol(t *testing.T) {
	tests := []struct {
		symbol      string
		wantBase    string
		wantQuote   string
		description string
	}{
		{"BTCUSDT", "BTC", "USDT", "BTC/USDT"},
		{"ETHUSDC", "ETH", "USDC", "ETH/USDC"},
		{"BNBBUSD", "BNB", "BUSD", "BNB/BUSD"},
		{"DOGEUSDT", "DOGE", "USDT", "DOGE/USDT"},
		{"BTCEUR", "BTC", "EUR", "BTC/EUR"},
		{"ETHBTC", "ETH", "BTC", "ETH/BTC"},
		{"SOLUSDT", "SOL", "USDT", "SOL/USDT"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			gotBase, gotQuote := parseSymbol(tt.symbol)
			if gotBase != tt.wantBase {
				t.Errorf("parseSymbol(%s) base = %s, want %s", tt.symbol, gotBase, tt.wantBase)
			}
			if gotQuote != tt.wantQuote {
				t.Errorf("parseSymbol(%s) quote = %s, want %s", tt.symbol, gotQuote, tt.wantQuote)
			}
		})
	}
}
