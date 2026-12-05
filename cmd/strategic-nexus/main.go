package main

// =============================================================================
// ESSENTIAL PROCESS:
// Boots and initializes the 01-Strategic-Nexus Go microservice. Sets up validated
// AppConfig/VERSION.txt version logging, TimescaleDB connectivity, Gemini API key,
// CLI subcommand dispatch, or background REST + Telegram adapters.
// Failure Policy: Fail-Fast with os.Exit(1) if AppConfig fails to load; WARNING
// and volatile/headless continuation only when optional DB or REST capabilities are absent.
//
// DATA FLOW:
// 1. AppConfig + VERSION.txt -> universal logger + decrypted TimescaleCap & GeminiCap.
// 2. store.NewDBManager + evolution.NewEvolutionPipeline -> core.NewStrategicController.
// 3. CLI mode -> dispatchCLISubcommand | Daemon mode -> rest.MFEClient + telegram.TelegramClient.
//
// KEY PARAMETERS:
// - appConfig.GetVersion(): Authoritative version resolved strictly from VERSION.txt.
// - timescale_db / strategic_nexus capabilities: Explicit endpoint and credential bindings.
// =============================================================================

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/Bastien-Antigravity/strategic-nexus/src/core"
	"github.com/Bastien-Antigravity/strategic-nexus/src/evolution"
	"github.com/Bastien-Antigravity/strategic-nexus/src/interfaces"
	"github.com/Bastien-Antigravity/strategic-nexus/src/models"
	"github.com/Bastien-Antigravity/strategic-nexus/src/rest"
	"github.com/Bastien-Antigravity/strategic-nexus/src/store"
	"github.com/Bastien-Antigravity/strategic-nexus/src/telegram"

	toolbox_config "github.com/Bastien-Antigravity/microservice-toolbox/go/pkg/config"
	toolbox_lifecycle "github.com/Bastien-Antigravity/microservice-toolbox/go/pkg/lifecycle"
	unilog "github.com/Bastien-Antigravity/universal-logger/src/bootstrap"
	unilog_config "github.com/Bastien-Antigravity/universal-logger/src/config"
)

// -----------------------------------------------------------------------------

var buildVersion string

// -----------------------------------------------------------------------------

func resolveDBManager(appConfig *toolbox_config.AppConfig, appLogger interfaces.Logger) *store.DBManager {
	var tsCap models.TimescaleCap
	if err := appConfig.GetCapability("timescale_db", &tsCap); err != nil {
		appLogger.Warning("Database capability 'timescale_db' unresolvable: %v. Running without persistent DB.", err)
		return nil
	}

	dbPort, portErr := strconv.Atoi(strings.TrimSpace(tsCap.Port))
	if strings.TrimSpace(tsCap.IP) == "" || portErr != nil || dbPort <= 0 || strings.TrimSpace(tsCap.DBName) == "" {
		appLogger.Warning("Database capability 'timescale_db' incomplete (ip=%q, port=%q, db=%q). Running without persistent DB.",
			tsCap.IP, tsCap.Port, tsCap.DBName)
		return nil
	}

	dbPassword := tsCap.Password
	if dbPassword != "" {
		decPass, err := appConfig.DecryptSecret(dbPassword)
		if err != nil {
			appLogger.Warning("Failed to decrypt timescale_db password: %v. Running without persistent DB.", err)
			return nil
		}
		dbPassword = decPass
	}

	dbManager, err := store.NewDBManager(tsCap.IP, dbPort, tsCap.User, dbPassword, tsCap.DBName, appLogger)
	if err != nil {
		appLogger.Warning("Database connection failed: %v. Running in volatile fallback mode.", err)
		return nil
	}
	return dbManager
}

// -----------------------------------------------------------------------------

func resolveRESTListenAddr(appConfig *toolbox_config.AppConfig) string {
	var nexusCap models.StrategicNexusCap
	if err := appConfig.GetCapability("strategic_nexus", &nexusCap); err == nil {
		host := strings.TrimSpace(nexusCap.IP)
		port := strings.TrimSpace(nexusCap.MFEPort)
		if host != "" && port != "" {
			return net.JoinHostPort(host, port)
		}
	}
	if addr, err := appConfig.GetListenAddr("strategic_nexus"); err == nil && addr != "" {
		return addr
	}
	return ""
}

// -----------------------------------------------------------------------------

func main() {
	appConfig, err := toolbox_config.LoadConfig("standalone", []string{"prompt-name", "prompt-path", "dry-run"})
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Critical config loading error: %v\n", err)
		os.Exit(1)
	}

	_, appLogger := unilog.Init("strategic-nexus", appConfig.Profile, "no_lock", "INFO", false, &unilog_config.DistConfig{Config: appConfig.Config})
	defer appLogger.Close()

	appConfig.Logger = appLogger
	if buildVersion != "" {
		appLogger.Info("Initializing Strategic-Nexus (version %s, profile %s)...", buildVersion, appConfig.Profile)
	} else {
		appLogger.Info("Initializing Strategic-Nexus (profile %s)...", appConfig.Profile)
	}

	dbManager := resolveDBManager(appConfig, appLogger)
	if dbManager != nil {
		defer dbManager.Close()
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		var geminiCap models.GeminiCap
		if err := appConfig.GetCapability("gemini", &geminiCap); err == nil && geminiCap.APIKey != "" {
			if decKey, decErr := appConfig.DecryptSecret(geminiCap.APIKey); decErr == nil {
				apiKey = decKey
			} else {
				appLogger.Warning("Failed to decrypt gemini api_key capability: %v", decErr)
			}
		}
	}

	evolPipeline := evolution.NewEvolutionPipeline(dbManager, appLogger, apiKey)
	controller := core.NewStrategicController(dbManager, evolPipeline, appLogger)

	if len(os.Args) >= 2 && !strings.HasPrefix(os.Args[1], "-") {
		dispatchCLISubcommand(controller, appLogger, os.Args[1], os.Args[2:])
		return
	}

	lm := toolbox_lifecycle.NewManagerWithLogger(appLogger)

	if listenAddr := resolveRESTListenAddr(appConfig); listenAddr != "" {
		mfeClient := rest.NewMFEClient(controller, appLogger, listenAddr)
		if err := mfeClient.Start(context.Background()); err != nil {
			appLogger.Error("Failed to start REST server: %v", err)
		} else {
			lm.Register("StopRESTServer", func() error {
				return mfeClient.Stop(context.Background())
			})
		}
	} else {
		appLogger.Warning("REST listen address not configured under 'strategic_nexus'; HTTP REST adapter disabled.")
	}

	teleClient := telegram.NewTelegramClient(controller, appLogger)
	if err := teleClient.Start(context.Background()); err != nil {
		appLogger.Error("Failed to start Telegram subscriber: %v", err)
	}

	lm.Wait(context.Background())
}
