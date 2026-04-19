package bybit

import (
	bybit_service "cripty-bot/src/services/bybit"

	bybit "github.com/wuhewuhe/bybit.go.api"
)

var Client *bybit.Client

// ===== Bybit Client Setup =====
// CreateBybitConfig loads credentials, builds the Bybit client,
// and shares it with the service layer.
func CreateBybitConfig() {
	keys = LoadCryptoEnvironment()
	Client = NewCryptoClient()

	bybit_service.ObtainBybitClient(Client) // Send the client to the bot layer.
}

// NewCryptoClient creates a Bybit HTTP client for mainnet.
func NewCryptoClient() *bybit.Client {
	return bybit.NewBybitHttpClient(keys.apiKey, keys.secretKey, bybit.WithBaseURL(bybit.MAINNET))
}
