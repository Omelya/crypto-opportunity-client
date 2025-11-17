package exchange

import (
	"fmt"
	"log"
)

// Validator validates exchange API keys
type Validator struct {
	factory *Factory
}

// NewValidator creates a new validator
func NewValidator(factory *Factory) *Validator {
	return &Validator{
		factory: factory,
	}
}

// Validate validates API keys for an exchange
func (v *Validator) Validate(exchangeName string) (*ValidationResult, error) {
	client, err := v.factory.GetClient(exchangeName)
	if err != nil {
		return nil, err
	}

	log.Printf("🔍 Validating %s API keys...", exchangeName)

	result, err := client.ValidateKeys()
	if err != nil {
		return nil, err
	}

	if !result.IsValid {
		log.Printf("❌ %s API keys validation failed: %s", exchangeName, result.Error)
		return result, nil
	}

	log.Printf("✅ %s API keys validated successfully", exchangeName)
	log.Printf("   Permissions: %v", result.Permissions)

	// Log significant balances
	if len(result.Balance) > 0 {
		log.Printf("   Balances:")
		for asset, balance := range result.Balance {
			if balance > 0 {
				log.Printf("     %s: %.8f", asset, balance)
			}
		}
	}

	return result, nil
}

// ValidateAll validates all registered exchanges
func (v *Validator) ValidateAll() map[string]*ValidationResult {
	results := make(map[string]*ValidationResult)

	exchanges := v.factory.ListClients()
	for _, exchange := range exchanges {
		result, err := v.Validate(exchange)
		if err != nil {
			results[exchange] = &ValidationResult{
				IsValid: false,
				Error:   err.Error(),
			}
		} else {
			results[exchange] = result
		}
	}

	return results
}

// CheckBalance checks if exchange has sufficient balance for trading
func (v *Validator) CheckBalance(exchangeName, asset string, minAmount float64) (bool, error) {
	client, err := v.factory.GetClient(exchangeName)
	if err != nil {
		return false, err
	}

	balance, err := client.GetBalance(asset)
	if err != nil {
		return false, err
	}

	if balance.Free < minAmount {
		return false, fmt.Errorf("insufficient balance: have %.8f, need %.8f", balance.Free, minAmount)
	}

	return true, nil
}

// CheckPermissions checks if API key has required permissions
func (v *Validator) CheckPermissions(exchangeName string, requiredPermissions []string) (bool, error) {
	result, err := v.Validate(exchangeName)
	if err != nil {
		return false, err
	}

	if !result.IsValid {
		return false, fmt.Errorf("API keys not valid")
	}

	// Check if all required permissions are present
	permMap := make(map[string]bool)
	for _, perm := range result.Permissions {
		permMap[perm] = true
	}

	for _, required := range requiredPermissions {
		if !permMap[required] {
			return false, fmt.Errorf("missing permission: %s", required)
		}
	}

	return true, nil
}
