package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"go-payment-gateway/handler"
	"go-payment-gateway/models"
	"go-payment-gateway/paymentServices"
)

func init() {
	// Load configuration
	err := models.LoadConfig("config.json")
	if err != nil {
		log.Printf("Warning: Could not load config file: %v", err)
		log.Println("Using default configuration...")
	}
}

func main() {
	fmt.Println("Initializing Payment Gateway...")

	// Initialize the payment gateway
	gateway := paymentServices.NewPaymentGateway()

	// Create providers with configurations
	providerA := paymentServices.NewProviderA(models.Config.ProviderAConfig)
	providerB := paymentServices.NewProviderB(models.Config.ProviderBConfig)

	// Register providers with the gateway
	gateway.Register(providerA)
	gateway.Register(providerB)

	// Initialize handlers
	paymentHandler := handler.NewPaymentHandler(gateway)

	// Setup Gin router
	r := gin.Default()

	// Add middleware for logging
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// API routes
	api := r.Group("/api/v1")
	{
		// Payment processing
		api.POST("/payment", paymentHandler.ProcessPayment)

		// Provider information
		api.GET("/providers", paymentHandler.GetProviders)

		// Health check
		api.GET("/health", paymentHandler.GetHealth)
	}

	fmt.Println("Payment Gateway Server starting on port :8000")
	if err := r.Run(":8000"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
