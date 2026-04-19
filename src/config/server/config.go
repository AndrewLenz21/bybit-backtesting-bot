package server

import (
	"context"
	"fmt"
	"time"

	"github.com/labstack/echo/v4"
)

var server *echo.Echo

// ===== Server Initialization =====
// NewServer creates and stores the Echo server instance.
func NewServer() {
	fmt.Println("Starting server with echo...")
	server = echo.New()
}

// ===== Server Lifecycle =====
// StartServer runs the server on the provided port.
func StartServer(port int) error {
	portStr := fmt.Sprintf(":%d", port)
	err := server.Start(portStr)
	return err
}

// GetServer returns the shared Echo server instance.
func GetServer() *echo.Echo {
	return server
}

// StopServer gracefully shuts down the server with a timeout.
func StopServer(seconds time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), seconds)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		server.Logger.Fatal(err)
		fmt.Printf("Error during server shutdown: %s\n", err)
	} else {
		fmt.Println("Server shutdown gracefully")
	}

	fmt.Println("Graceful Shutdown done!")
}
