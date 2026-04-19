package bybit

import (
	"os"

	"github.com/joho/godotenv"
	bybit_connector "github.com/wuhewuhe/bybit.go.api"
)

// ===== Shared Credentials State =====
var keys *Credentials

// Credentials holds Bybit API auth data and websocket endpoint.
type Credentials struct {
	apiKey    string
	secretKey string
	wsURL     string
}

// ===== Environment Loading =====
// LoadCryptoEnvironment reads Bybit credentials from environment variables.
func LoadCryptoEnvironment() *Credentials {
	godotenv.Load()
	// Build credentials from environment and connector constants.
	keys := &Credentials{
		apiKey:    os.Getenv("BYBIT_API_KEY"),
		secretKey: os.Getenv("BYBIT_SECRET_KEY"),
		wsURL:     bybit_connector.WEBSOCKET_PRIVATE_MAINNET,
	}

	return keys
}
