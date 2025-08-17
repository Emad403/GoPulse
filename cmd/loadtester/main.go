package main

import (
	"flag"
	"fmt"
	"golang-load-tester/internal/server"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	var port = flag.Int("port", 8080, "Port to run the web server on")
	flag.Parse()

	fmt.Printf("Starting Go Load Tester on port %d\n", *port)

	// Initialize server
	srv := server.NewServer()

	// Start server
	if err := srv.Start(*port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Set up graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal
	<-c
	fmt.Println("\nShutting down gracefully...")

	// Stop server
	if err := srv.Stop(); err != nil {
		log.Printf("Error stopping server: %v", err)
	}

	log.Println("Server stopped")
}
