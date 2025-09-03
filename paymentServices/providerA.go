package paymentServices

import (
	"fmt"
	"go-payment-gateway/models"
	"time"
)

type ProviderA struct {
	Name           string
	ProviderConfig models.ProviderAConfiguration
}

func NewProviderA(config models.ProviderAConfiguration) *ProviderA {
	return &ProviderA{
		Name:           "ProviderA",
		ProviderConfig: config,
	}
}

func (p *ProviderA) GetName() string {
	return p.Name
}

func (p *ProviderA) GetProviderConfig() models.ProviderAConfiguration {
	return p.ProviderConfig
}

// Implementation of PaymentProvider interface - now returns provider-specific response
func (p *ProviderA) ProcessPayment(request models.PaymentRequest) (interface{}, error) {
	// Validate request
	if request.Amount <= 0 {
		return nil, &models.PaymentError{
			Code:     "INVALID_AMOUNT",
			Message:  "Amount must be positive",
			Provider: p.Name,
		}
	}

	// Simulate provider-specific business logic
	if request.Amount > 100000 {
		// Return Provider A specific error format
		providerError := &models.ProviderAError{
			ErrorCode: "INSUFFICIENT_FUNDS",
			Message:   "Not enough balance",
		}
		return nil, providerError
	}

	// Simulate API call to Provider A and return provider-specific response directly
	providerResponse := &models.ProviderAResponse{
		TransactionID: fmt.Sprintf("TXN%d", time.Now().Unix()),
		Status:        "APPROVED",
		Amount:        request.Amount,
		Currency:      request.Currency,
		Timestamp:     time.Now().Format(time.RFC3339),
	}

	// Return provider-specific response directly
	return providerResponse, nil
}

func (p *ProviderA) IsHealthy() bool {
	// Simple health check - in real implementation, you'd ping the provider's API
	return true
}
