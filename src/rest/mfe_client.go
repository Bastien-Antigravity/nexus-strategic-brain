package rest

// =============================================================================
// ESSENTIAL PROCESS:
// HTTP REST server adapter exposing /status and /command endpoints for frontend
// OpenMFE widgets to query Strategic-Nexus status and dispatch strategic commands.
// Failure Policy: Method/decode validation returns 4xx; bounded HTTP read/idle timeouts.
//
// DATA FLOW:
// 1. Input: HTTP POST/GET payloads on /status or /command.
// 2. Logic: Decodes models.CommandPayload and invokes interfaces.CommandProcessor.
// 3. Output: JSON-serialized response returned to the HTTP caller.
//
// KEY PARAMETERS:
// - listenAddr: Explicitly configured HTTP bind address (host:port).
// - controller: interfaces.CommandProcessor executing dispatched commands.
// =============================================================================

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bastien-Antigravity/strategic-nexus/src/interfaces"
	"github.com/Bastien-Antigravity/strategic-nexus/src/models"
)

// -----------------------------------------------------------------------------

// MFEClient wraps the HTTP REST server adapter for Strategic-Nexus.
type MFEClient struct {
	controller interfaces.CommandProcessor
	logger     interfaces.Logger
	listenAddr string
	server     *http.Server
}

// -----------------------------------------------------------------------------

// NewMFEClient constructs a REST adapter bound to an explicit listenAddr.
func NewMFEClient(controller interfaces.CommandProcessor, logger interfaces.Logger, listenAddr string) *MFEClient {
	return &MFEClient{
		controller: controller,
		logger:     logger,
		listenAddr: listenAddr,
	}
}

// -----------------------------------------------------------------------------

// Start launches the HTTP REST server on the configured listenAddr.
func (mfe *MFEClient) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		res := map[string]interface{}{
			"status":     "active",
			"repository": "01-Strategic-Nexus",
			"healthy":    true,
		}
		_ = json.NewEncoder(w).Encode(res)
	})

	mux.HandleFunc("/command", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload models.CommandPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		res, err := mfe.controller.ProcessCommand(r.Context(), payload.Command, payload.Args)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "error", "message": err.Error()})
			return
		}

		_ = json.NewEncoder(w).Encode(res)
	})

	mfe.server = &http.Server{
		Addr:              mfe.listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	mfe.logger.Info("MFEClient: Starting HTTP REST API portal on %s...", mfe.listenAddr)

	go func() {
		if err := mfe.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			mfe.logger.Error("MFEClient: Server failed: %v", err)
		}
	}()

	return nil
}

// -----------------------------------------------------------------------------

// Stop gracefully shuts down the HTTP server within a bounded 3s timeout.
func (mfe *MFEClient) Stop(ctx context.Context) error {
	if mfe.server != nil {
		shutdownCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return mfe.server.Shutdown(shutdownCtx)
	}
	return nil
}
