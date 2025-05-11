package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/lazyengs/lazynx/lazynx/internal/program"
	"github.com/lazyengs/lazynx/pkg/nxlsclient"
	"github.com/lazyengs/lazynx/pkg/nxlsclient/commands"
	"go.lsp.dev/protocol"
	"go.uber.org/zap"
)

func main() {
	_logger, _ := zap.NewDevelopment()
	logger := _logger.Sugar()
	defer logger.Sync()

	logger.Debugw("Starting Nx client playground")

	// Get the workspace path
	currentNxWorkspacePath, err := filepath.Abs("..")
	if err != nil {
		logger.Fatal(err)
	}
	logger.Debugw("Using workspace path", "path", currentNxWorkspacePath)

	// Create the client with verbose logging
	client := nxlsclient.NewClient(currentNxWorkspacePath, true)

	// Create a cancellable context for the main app
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Ensure context is cancelled when main exits

	// Ctrl+c like signal detection
	signalChan := make(chan os.Signal, 2)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	// Channel for initialization result
	ch := make(chan *commands.InitializeRequestResult)

	// Start client in a goroutine
	go func() {
		logger.Debugw("Starting client...")
		params := &protocol.InitializeParams{
			RootURI: protocol.DocumentURI(client.NxWorkspacePath),
			Capabilities: protocol.ClientCapabilities{
				Workspace: &protocol.WorkspaceClientCapabilities{
					Configuration: true,
				},
				TextDocument: &protocol.TextDocumentClientCapabilities{},
			},
			InitializationOptions: map[string]any{
				"workspacePath": client.NxWorkspacePath,
			},
		}
		err := client.Start(ctx, params, ch)
		if err != nil {
			logger.Errorw("Error starting client", "error", err)
		}
	}()

	// Setup signal handler for graceful shutdown
	go func() {
		sig := <-signalChan
		logger.Debugw("Received signal", "signal", sig)

		logger.Debugw("Starting shutdown sequence")
		// Stop the client - this will also stop the daemon
		client.Stop(ctx)
		logger.Debugw("Shutdown sequence completed")

		// Cancel the main context to stop everything
		cancel()
		signal.Stop(signalChan)

		// Ensure clean exit
		logger.Sync()
		os.Exit(0)
	}()

	// Wait for initialization to complete
	logger.Debugw("Waiting for initialization...")
	init, ok := <-ch
	if !ok {
		logger.Errorw("Initialization channel closed unexpectedly")
		return
	}
	logger.Debugw("Initialization complete", "capabilities", init.Capabilities)

	// Get the commander for sending requests
	logger.Debugw("Executing commands...")
	commander := client.Commander
	if commander == nil {
		logger.Errorw("Commander is nil, cannot execute commands")
		return
	}

	p := program.Create(client, ctx)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting program: %v", err)
		os.Exit(1)
	}

	<-ctx.Done()
	logger.Debugw("Main context done, exiting")
}
