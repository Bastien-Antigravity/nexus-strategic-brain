package core

// =============================================================================
// ESSENTIAL PROCESS:
// Unified command controller coordinating database milestone logging, prompt
// evolution orchestration, persona scaffolding, and strategic memory sync.
// Failure Policy: Nil-safe DB logging; Fail-Fast error return on invalid commands or missing flags.
//
// DATA FLOW:
// 1. ProcessCommand dispatches strategic commands to controller methods.
// 2. LogMilestone persists operational milestones via interfaces.DecisionStore.
// 3. TriggerEvolution invokes interfaces.EvolutionRunner for candidate mutation/eval.
//
// KEY PARAMETERS:
// - db: Optional interfaces.DecisionStore persistence backend (nil-safe fallback).
// - evol: interfaces.EvolutionRunner pipeline executor.
// - logger: interfaces.Logger instance.
// =============================================================================

import (
	"context"
	"fmt"
	"strings"

	"github.com/Bastien-Antigravity/strategic-nexus/src/interfaces"
)

// -----------------------------------------------------------------------------

// StrategicController orchestrates Strategic-Nexus operations across storage, evolution, and vault sync.
type StrategicController struct {
	db     interfaces.DecisionStore
	evol   interfaces.EvolutionRunner
	logger interfaces.Logger
}

// -----------------------------------------------------------------------------

// NewStrategicController constructs a StrategicController bound to store, evolution, and logger interfaces.
func NewStrategicController(db interfaces.DecisionStore, evol interfaces.EvolutionRunner, logger interfaces.Logger) *StrategicController {
	return &StrategicController{
		db:     db,
		evol:   evol,
		logger: logger,
	}
}

// -----------------------------------------------------------------------------

// LogMilestone records an operational milestone to the configured DecisionStore.
func (sc *StrategicController) LogMilestone(ctx context.Context, sessionID, milestone, action, outcome string) (map[string]interface{}, error) {
	if sc.db != nil {
		if err := sc.db.LogAction(ctx, sessionID, milestone, action, outcome); err != nil {
			return nil, err
		}
	}
	return map[string]interface{}{
		"status":    "success",
		"milestone": milestone,
	}, nil
}

// -----------------------------------------------------------------------------

// TriggerEvolution runs an evolutionary prompt improvement pass on the target prompt.
func (sc *StrategicController) TriggerEvolution(ctx context.Context, promptName, currentPromptPath string, dryRun bool) (map[string]interface{}, error) {
	if err := sc.evol.RunEvolution(ctx, promptName, currentPromptPath, dryRun); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"status": "success",
		"prompt": promptName,
	}, nil
}

// -----------------------------------------------------------------------------

// ProcessCommand routes CLI, REST, and Telegram strategic command invocations.
func (sc *StrategicController) ProcessCommand(ctx context.Context, command string, args []string) (map[string]interface{}, error) {
	sc.logger.Info("Controller: Processing incoming command '%s'", command)

	switch command {
	case "sync-strategic-memory":
		vaultRoot := ".."
		if len(args) > 0 {
			vaultRoot = args[0]
		}
		return sc.SyncStrategicMemory(ctx, vaultRoot)

	case "log-milestone":
		sessionID := "default_session"
		if len(args) > 0 {
			sessionID = args[0]
		}
		milestone := "general"
		if len(args) > 1 {
			milestone = args[1]
		}
		action := "action"
		if len(args) > 2 {
			action = args[2]
		}
		outcome := "completed"
		if len(args) > 3 {
			outcome = args[3]
		}
		return sc.LogMilestone(ctx, sessionID, milestone, action, outcome)

	case "run-evolution":
		promptName := "Python-Integration-Specialist"
		dryRun := false
		promptPath := ""
		var positional []string
		for _, arg := range args {
			if arg == "--dry-run" {
				dryRun = true
			} else if !strings.HasPrefix(arg, "-") {
				positional = append(positional, arg)
			}
		}
		if len(positional) > 0 {
			promptName = positional[0]
		}
		if len(positional) > 1 {
			promptPath = positional[1]
		}
		return sc.TriggerEvolution(ctx, promptName, promptPath, dryRun)

	case "create-persona":
		name := ""
		level := "03"
		specialty := ""

		for i := 0; i < len(args); i++ {
			if args[i] == "--name" && i+1 < len(args) {
				name = args[i+1]
				i++
			} else if args[i] == "--level" && i+1 < len(args) {
				level = args[i+1]
				i++
			} else if args[i] == "--specialty" && i+1 < len(args) {
				specialty = args[i+1]
				i++
			}
		}

		if name == "" {
			return nil, fmt.Errorf("missing required parameter '--name'")
		}
		return sc.CreatePersona(ctx, name, level, specialty)
	}

	return nil, fmt.Errorf("unknown strategic command: %s", command)
}
