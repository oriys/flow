package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cyo/flow/internal/action"
	"github.com/cyo/flow/internal/api"
	"github.com/cyo/flow/internal/config"
	"github.com/cyo/flow/internal/engine"
	"github.com/cyo/flow/internal/expression"
	"github.com/cyo/flow/internal/storage/file"
	"github.com/cyo/flow/internal/trigger"
	"github.com/cyo/flow/web"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log.Println("Starting Flow workflow engine...")

	// Initialize expression engine
	exprEngine := expression.NewEngine()

	// Initialize storage
	store, err := file.NewFileStore(cfg.Storage.WorkflowDir, cfg.Storage.ExecutionDir)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// Initialize action registry
	registry := action.NewRegistry()

	// Initialize executor
	executor := engine.NewExecutor(store, store, registry, exprEngine)

	// Initialize trigger manager
	triggerManager := trigger.NewManager(store, executor)

	// Start trigger manager
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := triggerManager.Start(ctx); err != nil {
		log.Fatalf("Failed to start trigger manager: %v", err)
	}

	// Initialize router
	router := api.NewRouter(store, store, executor, triggerManager)

	// Setup static file serving for dashboard
	if err := api.SetupStatic(router.Handler(), web.StaticFS); err != nil {
		log.Printf("Warning: Failed to setup static files: %v", err)
	}

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: router.Handler(),
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	if err := triggerManager.Stop(shutdownCtx); err != nil {
		log.Printf("Trigger manager stop error: %v", err)
	}

	log.Println("Server stopped")
}
