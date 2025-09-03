package handler

import (
	"go-payment-gateway/models"
	"go-payment-gateway/paymentServices"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	gateway *paymentServices.PaymentGateway
}

func NewPaymentHandler(gateway *paymentServices.PaymentGateway) *PaymentHandler {
	return &PaymentHandler{
		gateway: gateway,
	}
}

// ProcessPayment handles payment processing requests
func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	var request struct {
		Provider string                `json:"provider" binding:"required"`
		Payment  models.PaymentRequest `json:"payment" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	response, err := h.gateway.ProcessPayment(request.Provider, request.Payment)
	if err != nil {
		// Handle different types of errors
		if paymentErr, ok := err.(*models.PaymentError); ok {
			switch paymentErr.Code {
			case "PROVIDER_NOT_FOUND":
				c.JSON(http.StatusNotFound, paymentErr)
			case "PROVIDER_UNHEALTHY":
				c.JSON(http.StatusServiceUnavailable, paymentErr)
			case "INVALID_AMOUNT", "INVALID_CURRENCY", "INVALID_CUSTOMER":
				c.JSON(http.StatusBadRequest, paymentErr)
			default:
				c.JSON(http.StatusInternalServerError, paymentErr)
			}
		} else if providerAErr, ok := err.(*models.ProviderAError); ok {
			// Handle Provider A specific errors
			c.JSON(http.StatusPaymentRequired, providerAErr)
		} else if providerBErr, ok := err.(*models.ProviderBError); ok {
			// Handle Provider B specific errors
			c.JSON(http.StatusPaymentRequired, providerBErr)
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Internal server error",
				"details": err.Error(),
			})
		}
		return
	}

	// Return the provider-specific response directly
	c.JSON(http.StatusOK, response)
}

// GetProviders returns available payment providers
func (h *PaymentHandler) GetProviders(c *gin.Context) {
	providers := h.gateway.GetAvailableProviders()
	health := h.gateway.GetProviderHealth()

	response := gin.H{
		"providers": providers,
		"health":    health,
	}

	c.JSON(http.StatusOK, response)
}

// GetHealth returns system health status
func (h *PaymentHandler) GetHealth(c *gin.Context) {
	health := h.gateway.GetProviderHealth()

	allHealthy := true
	for _, isHealthy := range health {
		if !isHealthy {
			allHealthy = false
			break
		}
	}

	status := "healthy"
	httpStatus := http.StatusOK
	if !allHealthy {
		status = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	response := gin.H{
		"status":    status,
		"providers": health,
	}

	c.JSON(httpStatus, response)
}
