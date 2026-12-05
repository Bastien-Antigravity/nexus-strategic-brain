package models

// =============================================================================
// ESSENTIAL PROCESS:
// Defines structured domain DTOs and capability schemas for 01-Strategic-Nexus,
// covering Obsidian memory synchronization records, database/AI capabilities,
// and REST command payloads.
//
// DATA FLOW:
// 1. Memory parsers deserialize markdown audits/patterns into DecisionItem structs.
// 2. AppConfig.GetCapability populates TimescaleCap, GeminiCap, and StrategicNexusCap.
// 3. REST POST /command decodes operator invocations into CommandPayload.
//
// KEY PARAMETERS:
// - DecisionItem: Canonical record synchronized into PostgreSQL strategic_decisions.
// - TimescaleCap / StrategicNexusCap / GeminiCap: Validated capability bindings.
// =============================================================================

// -----------------------------------------------------------------------------

// DecisionItem represents a parsed strategic decision, pattern, or anti-backlog entry.
type DecisionItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Content  string `json:"content"`
}

// -----------------------------------------------------------------------------

// TimescaleCap maps the timescale_db capability block from AppConfig.
type TimescaleCap struct {
	IP       string `json:"ip"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
}

// -----------------------------------------------------------------------------

// GeminiCap maps the gemini capability block from AppConfig.
type GeminiCap struct {
	APIKey string `json:"api_key"`
}

// -----------------------------------------------------------------------------

// StrategicNexusCap maps the strategic_nexus capability block from AppConfig.
type StrategicNexusCap struct {
	IP      string `json:"ip"`
	MFEPort string `json:"mfe_port"`
}

// -----------------------------------------------------------------------------

// CommandPayload represents an incoming REST POST /command request body.
type CommandPayload struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}
