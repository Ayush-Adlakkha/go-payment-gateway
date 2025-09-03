package models

import (
	"encoding/json"
	"io/ioutil"
	"time"
)

// Configuration structure
type Configuration struct {
	ENV             string                 `json:"env"`
	ProviderAConfig ProviderAConfiguration `json:"providerA"`
	ProviderBConfig ProviderBConfiguration `json:"providerB"`
}

type ProviderAConfiguration struct {
	ApiKey  string `json:"api_key"`
	BaseUrl string `json:"base_url"`
	Timeout int    `json:"time_out"`
}

type ProviderBConfiguration struct {
	ApiKey  string `json:"api_key"`
	BaseUrl string `json:"base_url"`
	Timeout int    `json:"time_out"`
}

// PaymentRequest represents a standardized payment request
type PaymentRequest struct {
	Amount      int    `json:"amount" validate:"required,min=1"`
	Currency    string `json:"currency" validate:"required,len=3"`
	CustomerID  string `json:"customer_id" validate:"required"`
	Description string `json:"description,omitempty"`
}

// PaymentResponse represents a standardized payment response
type PaymentResponse struct {
	TransactionID string                 `json:"transaction_id"`
	Status        PaymentStatus          `json:"status"`
	Amount        int                    `json:"amount"`
	Currency      string                 `json:"currency"`
	Timestamp     time.Time              `json:"timestamp"`
	Provider      string                 `json:"provider"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// PaymentStatus represents the status of a payment
type PaymentStatus string

const (
	StatusApproved PaymentStatus = "APPROVED"
	StatusFailed   PaymentStatus = "FAILED"
	StatusPending  PaymentStatus = "PENDING"
	StatusError    PaymentStatus = "ERROR"
)

// PaymentError represents a standardized error response
type PaymentError struct {
	Code     string                 `json:"code"`
	Message  string                 `json:"message"`
	Details  map[string]interface{} `json:"details,omitempty"`
	Provider string                 `json:"provider"`
}

func (e *PaymentError) Error() string {
	return e.Message
}

// Provider A's response format
type ProviderAResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Amount        int    `json:"amount"`
	Currency      string `json:"currency"`
	Timestamp     string `json:"timestamp"`
}

// Provider A's error format
type ProviderAError struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
}

func (e *ProviderAError) Error() string {
	return e.Message
}

// Provider B's response format
type ProviderBResponse struct {
	PaymentID string `json:"paymentId"`
	State     string `json:"state"`
	Value     struct {
		Amount       string `json:"amount"`
		CurrencyCode string `json:"currencyCode"`
	} `json:"value"`
	ProcessedAt int64 `json:"processedAt"`
}

// Provider B's error format
type ProviderBError struct {
	ErrorType string `json:"errorType"`
	Reason    string `json:"reason"`
	Details   struct {
		Code string `json:"code"`
	} `json:"details"`
}

func (e *ProviderBError) Error() string {
	return e.Reason
}

// Global configuration variable
var Config Configuration

// LoadConfig loads configuration from file
func LoadConfig(filename string) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &Config)
	if err != nil {
		return err
	}

	return nil
}
