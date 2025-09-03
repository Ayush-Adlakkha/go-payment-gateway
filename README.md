# Go Payment Gateway

A robust, multi-provider payment gateway built with Go and Gin framework. This service provides a unified interface for processing payments through multiple payment providers with automatic failover and health monitoring.

## 🚀 Features

- **Multi-Provider Support**: Integrate with multiple payment providers simultaneously
- **Unified API**: Single endpoint for all payment processing regardless of provider
- **Health Monitoring**: Real-time health checks for all payment providers
- **Automatic Validation**: Request validation and error handling
- **Thread-Safe**: Concurrent payment processing with proper synchronization
- **RESTful API**: Clean HTTP API with proper status codes and error responses
- **Configuration Management**: Environment-based configuration system

## 📋 Prerequisites

- Go 1.24.4 or higher
- Git

## 🛠️ Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd go-payment-gateway
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure the application**
   ```bash
   # Copy the configuration file
   cp manifest/LOCAL/config.json config.json
   
   # Edit the configuration with your provider details
   nano config.json
   ```

## ⚙️ Configuration

The application uses a JSON configuration file (`config.json`) with the following structure:

```json
{
  "env": "LOCAL",
  "providerA": {
    "api_key": "your-provider-a-api-key",
    "base_url": "https://api.provider-a.com",
    "time_out": 30
  },
  "providerB": {
    "api_key": "your-provider-b-api-key",
    "base_url": "https://api.provider-b.com",
    "time_out": 30
  }
}
```

### Configuration Parameters

- `env`: Environment name (e.g., LOCAL, STAGING, PRODUCTION)
- `providerA/providerB`: Provider-specific configurations
  - `api_key`: API key for the payment provider
  - `base_url`: Base URL for the provider's API
  - `time_out`: Request timeout in seconds

## 🚀 Running the Application

### Development Mode
```bash
go run main.go
```

### Production Build
```bash
# Build the application
go build -o payment-gateway main.go

# Run the binary
./payment-gateway
```

The server will start on port `8000` by default.

## 📚 API Documentation

### Base URL
```
http://localhost:8000/api/v1
```

### Endpoints

#### 1. Process Payment
**POST** `/payment`

Process a payment through a specific provider.

**Request Body:**
```json
{
  "provider": "providerA",
  "payment": {
    "amount": 1000,
    "currency": "USD",
    "customer_id": "customer123",
    "description": "Payment for services"
  }
}
```

**Response (Success):**
```json
{
  "transaction_id": "txn_123456789",
  "status": "APPROVED",
  "amount": 1000,
  "currency": "USD",
  "timestamp": "2024-01-15T10:30:00Z",
  "provider": "providerA"
}
```

**Response (Error):**
```json
{
  "code": "PROVIDER_NOT_FOUND",
  "message": "Provider 'invalidProvider' not found",
  "provider": "PaymentService"
}
```

#### 2. Get Available Providers
**GET** `/providers`

Get a list of all available payment providers and their health status.

**Response:**
```json
{
  "providers": ["providerA", "providerB"],
  "health": {
    "providerA": true,
    "providerB": false
  }
}
```

#### 3. Health Check
**GET** `/health`

Check the overall health status of the payment gateway.

**Response (Healthy):**
```json
{
  "status": "healthy",
  "providers": {
    "providerA": true,
    "providerB": true
  }
}
```

**Response (Degraded):**
```json
{
  "status": "degraded",
  "providers": {
    "providerA": true,
    "providerB": false
  }
}
```

### HTTP Status Codes

- `200 OK`: Request successful
- `400 Bad Request`: Invalid request format or validation error
- `404 Not Found`: Provider not found
- `402 Payment Required`: Payment processing failed
- `503 Service Unavailable`: Provider is unhealthy
- `500 Internal Server Error`: Server error

## 🏗️ Architecture

### Project Structure
```
go-payment-gateway/
├── main.go                    # Application entry point
├── go.mod                     # Go module file
├── go.sum                     # Go module checksums
├── config.json               # Configuration file
├── database/                 # Database related files
├── handler/
│   └── paymentHandler.go     # HTTP request handlers
├── models/
│   ├── models.go             # Data structures and configurations
│   └── paymentInterface.go   # Payment provider interfaces
├── paymentServices/
│   ├── multipaymentServices.go # Main payment gateway service
│   ├── providerA.go          # Provider A implementation
│   └── providerB.go          # Provider B implementation
└── manifest/
    └── LOCAL/
        └── config.json       # Environment-specific configs
```

### Key Components

1. **PaymentGateway**: Core service that manages multiple payment providers
2. **PaymentProvider Interface**: Standard interface for all payment providers
3. **PaymentHandler**: HTTP request handlers for the REST API
4. **Models**: Data structures for requests, responses, and configurations

### Design Patterns

- **Interface Segregation**: Each provider implements the `PaymentProvider` interface
- **Dependency Injection**: Providers are injected into the gateway
- **Factory Pattern**: Provider instances are created using factory functions
- **Strategy Pattern**: Different payment strategies for different providers

## 🔧 Adding New Payment Providers

To add a new payment provider:

1. **Create a new provider file** in `paymentServices/` (e.g., `providerC.go`)
2. **Implement the PaymentProvider interface**:
   ```go
   type ProviderC struct {
       config ProviderCConfiguration
   }
   
   func (p *ProviderC) GetName() string {
       return "providerC"
   }
   
   func (p *ProviderC) ProcessPayment(request models.PaymentRequest) (interface{}, error) {
       // Implementation
   }
   
   func (p *ProviderC) IsHealthy() bool {
       // Health check implementation
   }
   ```
3. **Add configuration** to `models/models.go`
4. **Register the provider** in `main.go`

## 🧪 Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests in verbose mode
go test -v ./...
```

### Manual Testing with curl

```bash
# Process a payment
curl -X POST http://localhost:8000/api/v1/payment \
  -H "Content-Type: application/json" \
  -d '{
    "provider": "providerA",
    "payment": {
      "amount": 1000,
      "currency": "USD",
      "customer_id": "customer123",
      "description": "Test payment"
    }
  }'

# Get available providers
curl http://localhost:8000/api/v1/providers

# Health check
curl http://localhost:8000/api/v1/health
```

