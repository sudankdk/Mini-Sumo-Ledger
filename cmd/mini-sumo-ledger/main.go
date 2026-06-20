// @title Mini-Sumo-Ledger API
// @version 1.0
// @description This is the API documentation for the Mini-Sumo-Ledger application, which provides a simple financial ledger management system. The API allows users to create, retrieve, update, and delete ledgers, as well as manage transactions and accounts within those ledgers. The documentation includes details on the available endpoints, request and response formats, and authentication requirements.
// @host localhost:8080
// @BasePath /api/v1
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"fmt"
	"net/http"

	"github.com/sudankdk/ledger/config"
	"github.com/sudankdk/ledger/internal/db/connection"
	"github.com/sudankdk/ledger/internal/handler"
	"github.com/sudankdk/ledger/internal/repo"
	"github.com/sudankdk/ledger/internal/router"
	"github.com/sudankdk/ledger/internal/service"
)

func main() {
	fmt.Print("Hello sumo")

	// config setup
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}
	fmt.Println("Config loaded")

	db, err := connection.NewDB(cfg)
	if err != nil {
		fmt.Printf("Error creating database connection: %v\n", err)
		return
	}
	defer db.Close()
	fmt.Println("Database connection established")

	// repo setup
	ledgerRepo := repo.NewLedgerRepository(db)

	// service setup
	ledgerService := service.NewLedgerService(ledgerRepo)

	// handler setup
	ledgerHandler := handler.NewLedgerHandler(ledgerService)

	// router setup
	router := router.NewRouteHandler(&router.RouteHandler{
		LedgerHandler: *ledgerHandler,
	})

	// start server
	fmt.Println("Server is running on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
