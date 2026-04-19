package main

import (
	"cripty-bot/src/config/bybit"
	"cripty-bot/src/config/server"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// START server
// ONLY FOR EDUCATIONAL PURPOSE, TRADING IS DANGEROUS
func main() {
	go ctrlC() //closing signal with Ctrl + C

	bybit.CreateBybitConfig() //client and websocket bybit

	server.NewServer()
	server.StartRoutes()
	server.StartServer(8080) //port 8080
}

// SHUTDOWN server
func ctrlC() {
	sigChannel := make(chan os.Signal, 1)

	signal.Notify(sigChannel, os.Interrupt, syscall.SIGTERM)
	<-sigChannel
	fmt.Println("Recieved interrupt signal, closing connections...")
	//server.StopServer(5)

	os.Exit(0)
}
