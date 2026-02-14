package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ojasinha/cobscur/internal/dashboard"
	"github.com/ojasinha/cobscur/internal/proxy"
	"github.com/ojasinha/cobscur/pkg/config"
)

func main() {
	port := flag.String("port", "8080", "Port to listen on")
	privacyLevel := flag.String("privacy", "medium", "Privacy level (low, medium, high)")
	noDashboard := flag.Bool("no-dashboard", false, "Disable TUI dashboard and use standard logging")
	flag.Parse()

	var cfg *config.Config
	switch *privacyLevel {
	case "low":
		cfg = config.FromPrivacyLevel(config.PrivacyLow)
	case "high":
		cfg = config.FromPrivacyLevel(config.PrivacyHigh)
	default:
		cfg = config.FromPrivacyLevel(config.PrivacyMedium)
	}
	cfg.Port = ":" + *port

	server := proxy.New(cfg, !*noDashboard)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\nShutting down...")
		server.Shutdown()
		os.Exit(0)
	}()

	go func() {
		log.Fatal(http.ListenAndServe(cfg.Port, server))
	}()

	if *noDashboard {
		fmt.Println("++ Cobscur ++")
		fmt.Println("Privacy Level:", cfg.PrivacyLevel)
		fmt.Printf("Starting proxy on http://localhost%s\n\n", cfg.Port)

		select {}
	} else {
		if err := dashboard.Run(server); err != nil {
			fmt.Printf("Error running dashboard: %v\n", err)
			os.Exit(1)
		}
	}
}
