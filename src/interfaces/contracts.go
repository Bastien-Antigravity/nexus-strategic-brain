package interfaces

// =============================================================================
// ESSENTIAL PROCESS:
// Single-source-of-truth behavioral contracts for 01-Strategic-Nexus, eliminating
// duplicated per-package logger, store, pipeline, and controller interfaces.
//
// DATA FLOW:
// 1. core.StrategicController depends only on DecisionStore, EvolutionRunner, and Logger.
// 2. rest.MFEClient and telegram.TelegramClient depend only on CommandProcessor and Logger.
//
// KEY PARAMETERS:
// - DecisionStore: Persistence operations for strategic milestones, skill proposals, and decisions.
// - EvolutionRunner: Prompt mutation and fitness evaluation pipeline contract.
// - CommandProcessor: Unified command execution entry point for adapters and CLI.
// =============================================================================

import (
	"context"
)

// -----------------------------------------------------------------------------

// Logger defines the normalized logging methods required across Strategic-Nexus packages.
type Logger interface {
	Info(format string, args ...interface{})
	Warning(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// -----------------------------------------------------------------------------

// DecisionStore abstracts PostgreSQL milestone, skill-proposal, and decision storage.
type DecisionStore interface {
	LogAction(ctx context.Context, sessionID, milestone, action, outcome string) error
	ProposeSkill(ctx context.Context, skillName, proposedRules, sourceTraceID string) error
	UpsertDecision(ctx context.Context, decisionID, title, category, content string) error
}

// -----------------------------------------------------------------------------

// EvolutionRunner executes evolutionary prompt optimization iterations.
type EvolutionRunner interface {
	RunEvolution(ctx context.Context, promptName, currentPromptPath string, dryRun bool) error
}

// -----------------------------------------------------------------------------

// CommandProcessor executes strategic CLI, REST, and Telegram commands.
type CommandProcessor interface {
	ProcessCommand(ctx context.Context, command string, args []string) (map[string]interface{}, error)
}
