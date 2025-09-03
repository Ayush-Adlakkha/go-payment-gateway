package models

// PaymentProvider defines the interface that all payment providers must implement
type PaymentProvider interface {
	GetName() string
	ProcessPayment(request PaymentRequest) (interface{}, error)
	IsHealthy() bool
}

// PaymentService defines the main service interface
type PaymentService interface {
	ProcessPayment(providerName string, request PaymentRequest) (interface{}, error)
	GetAvailableProviders() []string
	GetProviderHealth() map[string]bool
}
