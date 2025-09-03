package paymentServices

import (
	"fmt"
	"go-payment-gateway/models"
	"time"
)

type ProviderB struct {
	name            string
	providerBConfig models.ProviderBConfiguration
}

func NewProviderB(providerConfig models.ProviderBConfiguration) *ProviderB {
	return &ProviderB{
		name:            "ProviderB",
		providerBConfig: providerConfig,
	}
}

func (p *ProviderB) GetName() string {
	return p.name
}

func (p *ProviderB) ProcessPayment(request models.PaymentRequest) (interface{}, error) {
	// Validate request
	if request.Amount <= 0 {
		return nil, &models.PaymentError{
			Code:     "INVALID_AMOUNT",
			Message:  "Amount must be positive",
			Provider: p.name,
		}
	}

	// Simulate provider-specific business logic - Provider B might have different limits
	if request.Amount > 50000 {
		// Return Provider B specific error format
		providerError := &models.ProviderBError{
			ErrorType: "PAYMENT_FAILED",
			Reason:    "Card declined",
			Details: struct {
				Code string `json:"code"`
			}{
				Code: "E001",
			},
		}
		return nil, providerError
	}

	// Simulate currency validation specific to Provider B
	if request.Currency != "USD" && request.Currency != "EUR" {
		providerError := &models.ProviderBError{
			ErrorType: "CURRENCY_NOT_SUPPORTED",
			Reason:    "Currency not supported",
			Details: struct {
				Code string `json:"code"`
			}{
				Code: "E002",
			},
		}
		return nil, providerError
	}

	// Simulate API call to Provider B and return provider-specific response directly
	providerResponse := &models.ProviderBResponse{
		PaymentID: fmt.Sprintf("PAY-%d-XYZ", time.Now().Unix()),
		State:     "SUCCESS",
		Value: struct {
			Amount       string `json:"amount"`
			CurrencyCode string `json:"currencyCode"`
		}{
			Amount:       fmt.Sprintf("%.2f", float64(request.Amount)/100), // Convert cents to dollars
			CurrencyCode: request.Currency,
		},
		ProcessedAt: time.Now().Unix(),
	}

	// Return provider-specific response directly
	return providerResponse, nil
}

func (p *ProviderB) IsHealthy() bool {
	// Simple health check - in real implementation, you'd ping the provider's API
	return true
}
