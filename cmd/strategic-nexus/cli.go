// cli:allow-print

package main

// =============================================================================
// ESSENTIAL PROCESS:
// Handles direct CLI subcommand invocation (run-evolution, log-milestone,
// sync-strategic-memory, create-persona) for Strategic-Nexus before background
// daemon mode starts.
// Failure Policy: Fail-Fast exit code 1 with structured error output on command failure.
//
// DATA FLOW:
// 1. os.Args subcommand and trailing flags -> interfaces.CommandProcessor.ProcessCommand.
// 2. Formatted payload -> stdout (or error -> stderr + ERROR log).
//
// KEY PARAMETERS:
// - args: Process command-line arguments starting with os.Args[1].
// =============================================================================

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Bastien-Antigravity/strategic-nexus/src/interfaces"
)

// -----------------------------------------------------------------------------

// dispatchCLISubcommand executes a CLI subcommand synchronously and exits.
func dispatchCLISubcommand(processor interfaces.CommandProcessor, logger interfaces.Logger, subcommand string, cmdArgs []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := processor.ProcessCommand(ctx, subcommand, cmdArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Subcommand execution failed: %v\n", err)
		logger.Error("Subcommand execution failed: %v", err)
		os.Exit(1)
	}

	fmt.Printf("Command Status: SUCCESS\nPayload:\n")
	for k, v := range res {
		fmt.Printf("  %s: %v\n", k, v)
	}
}
