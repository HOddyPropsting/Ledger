package main

import (
	"net/http"

	"ledger/api"
)

func main() {

	// Create a new request multiplexer
	mux := http.NewServeMux()

	// Create a handler to handle incoming requests
	handler := api.NewLedgerHandler()
	// handler registers it's own endpoints
	handler.RegisterHandler(mux)

	// Run the server
	http.ListenAndServe(":8080", mux)
}
