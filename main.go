package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"go.ngs.io/google-slides-go-mcp/accounts"
	"go.ngs.io/google-slides-go-mcp/auth"
	"go.ngs.io/google-slides-go-mcp/config"
	"go.ngs.io/google-slides-go-mcp/server"
	"go.ngs.io/google-slides-go-mcp/slides"
)

func main() {
	// Set up logging immediately with no buffering
	log.SetOutput(os.Stderr)
	log.SetFlags(0) // Remove flags for cleaner MCP output

	// Check for version flag
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("google-slides-go-mcp v0.1.0")
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	// Configuration loaded successfully

	// Initialize account manager for multi-account support
	ctx := context.Background()
	accountManager, err := auth.NewAccountManager(ctx, cfg.OAuth)
	if err != nil {
		log.Fatalf("Failed to initialize account manager: %v", err)
	}
	log.Printf("[INFO] Account manager initialized with %d accounts\n", len(accountManager.ListAccounts()))

	// Initialize MCP server
	mcpServer := server.NewMCPServer(cfg)

	// Register services before starting the server
	log.Println("[INFO] Starting service registration...")
	if err := registerServices(mcpServer, accountManager, cfg); err != nil {
		log.Printf("[WARNING] Some services failed to register: %v", err)
	} else {
		log.Println("[INFO] All services registered successfully")
	}

	// Start the server (blocks until shutdown)
	if err := mcpServer.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func registerServices(srv *server.MCPServer, accountManager *auth.AccountManager, cfg *config.Config) error {
	// Register account management service
	if cfg.Services.Accounts.Enabled {
		accountsHandler := accounts.NewHandler(accountManager)
		srv.RegisterService("accounts", accountsHandler)
		log.Println("[DEBUG] Accounts service registered")
	}

	// Initialize and register Slides service with multi-account support
	if cfg.Services.Slides.Enabled {
		log.Println("[DEBUG] Initializing Slides service...")
		// Create service and multi-account service
		slidesService := slides.NewService(accountManager)
		slidesMultiAccount := slides.NewMultiAccountService(accountManager)

		// Combine tools from both services
		allTools := append(slidesService.GetTools(), slidesMultiAccount.GetTools()...)

		// Create a combined handler wrapper
		slidesHandler := server.NewCombinedHandler(
			allTools,
			func(ctx context.Context, name string, args json.RawMessage) (interface{}, error) {
				// Try regular service first
				result, err := slidesService.HandleToolCall(ctx, name, args)
				if err == nil {
					return result, nil
				}
				// Check if it's an "unknown tool" error
				if err.Error() == fmt.Sprintf("unknown tool: %s", name) {
					// Fall back to multi-account service
					return slidesMultiAccount.HandleToolCall(ctx, name, args)
				}
				// For other errors, return the original error
				return nil, err
			},
		)

		srv.RegisterService("slides", slidesHandler)
		log.Println("[DEBUG] Slides service registered with multi-account support")
	}

	return nil
}

func init() {
	// Logging is now set up in main()
}
