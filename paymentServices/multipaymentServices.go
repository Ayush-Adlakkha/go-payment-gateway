package paymentServices

import (
	"fmt"
	"go-payment-gateway/models"
	"sync"
)

type PaymentGateway struct {
	providers map[string]models.PaymentProvider
	mu        sync.RWMutex
}

func NewPaymentGateway() *PaymentGateway {
	return &PaymentGateway{
		providers: make(map[string]models.PaymentProvider),
	}
}

func (gateway *PaymentGateway) Register(paymentProvider models.PaymentProvider) {
	gateway.mu.Lock()
	defer gateway.mu.Unlock()
	gateway.providers[paymentProvider.GetName()] = paymentProvider
}

func (gateway *PaymentGateway) ProcessPayment(providerName string, request models.PaymentRequest) (interface{}, error) {
	gateway.mu.RLock()
	provider, exists := gateway.providers[providerName]
	gateway.mu.RUnlock()

	if !exists {
		return nil, &models.PaymentError{
			Code:     "PROVIDER_NOT_FOUND",
			Message:  fmt.Sprintf("Provider '%s' not found", providerName),
			Provider: "PaymentService",
		}
	}

	// Validate request
	if err := gateway.validateRequest(request); err != nil {
		return nil, err
	}

	// Check provider health before processing
	if !provider.IsHealthy() {
		return nil, &models.PaymentError{
			Code:     "PROVIDER_UNHEALTHY",
			Message:  fmt.Sprintf("Provider '%s' is currently unhealthy", providerName),
			Provider: providerName,
		}
	}

	return provider.ProcessPayment(request)
}

func (gateway *PaymentGateway) GetAvailableProviders() []string {
	gateway.mu.RLock()
	defer gateway.mu.RUnlock()

	providers := make([]string, 0, len(gateway.providers))
	for name := range gateway.providers {
		providers = append(providers, name)
	}
	return providers
}

func (gateway *PaymentGateway) GetPaymentProviders() map[string]models.PaymentProvider {
	gateway.mu.RLock()
	defer gateway.mu.RUnlock()
	return gateway.providers
}

func (gateway *PaymentGateway) validateRequest(request models.PaymentRequest) error {
	if request.Amount <= 0 {
		return &models.PaymentError{
			Code:     "INVALID_AMOUNT",
			Message:  "Amount must be greater than 0",
			Provider: "PaymentService",
		}
	}

	if len(request.Currency) != 3 {
		return &models.PaymentError{
			Code:     "INVALID_CURRENCY",
			Message:  "Currency must be 3 characters",
			Provider: "PaymentService",
		}
	}

	if request.CustomerID == "" {
		return &models.PaymentError{
			Code:     "INVALID_CUSTOMER",
			Message:  "Customer ID is required",
			Provider: "PaymentService",
		}
	}

	return nil
}

func (gateway *PaymentGateway) GetProviderHealth() map[string]bool {
	gateway.mu.RLock()
	defer gateway.mu.RUnlock()

	health := make(map[string]bool)
	for name, provider := range gateway.providers {
		health[name] = provider.IsHealthy()
	}
	return health
}
