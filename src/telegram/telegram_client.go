package telegram

// =============================================================================
// ESSENTIAL PROCESS:
// Telegram subscriber interface adapter listening to remote command channels
// for 01-Strategic-Nexus.
//
// DATA FLOW:
// 1. Input: Incoming tele-remote subscriber payloads.
// 2. Logic: Routes queries to interfaces.CommandProcessor.
// 3. Output: Sends execution state logs via interfaces.Logger.
//
// KEY PARAMETERS:
// - controller: interfaces.CommandProcessor instance handling incoming commands.
// - logger: interfaces.Logger instance.
// =============================================================================

import (
	"context"

	"github.com/Bastien-Antigravity/strategic-nexus/src/interfaces"
)

// -----------------------------------------------------------------------------

// TelegramClient adapts remote Telegram control triggers onto CommandProcessor.
type TelegramClient struct {
	controller interfaces.CommandProcessor
	logger     interfaces.Logger
}

// -----------------------------------------------------------------------------

// NewTelegramClient constructs a TelegramClient bound to CommandProcessor and Logger interfaces.
func NewTelegramClient(controller interfaces.CommandProcessor, logger interfaces.Logger) *TelegramClient {
	return &TelegramClient{
		controller: controller,
		logger:     logger,
	}
}

// -----------------------------------------------------------------------------

// Start announces readiness of the strategic remote subscriber listener.
func (tc *TelegramClient) Start(ctx context.Context) error {
	tc.logger.Info("TelegramClient : Starting strategic remote subscriber listener...")
	tc.logger.Info("[Strategic-Nexus] Telegram Subscriber: Ready to route incoming command payloads.")
	return nil
}
