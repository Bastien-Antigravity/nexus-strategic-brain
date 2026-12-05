package core

// =============================================================================
// ESSENTIAL PROCESS:
// Scaffolds governance squad role persona markdown definitions inside
// 07-Core-KMS/Role-Prompts mapped deterministically by canonical role level.
// Failure Policy: Fail-Fast error return if target role directory is missing or unwritable.
//
// DATA FLOW:
// 1. resolveRoleFolder maps numeric level codes ("00"-"14") to Role-Prompts subdirectories.
// 2. CreatePersona formats Title/PascalCase identifiers and writes the governed template file.
//
// KEY PARAMETERS:
// - name: Kebab-case persona slug (e.g. "security-specialist").
// - level: Canonical hierarchy code ("00"-"14", defaulting to "03").
// - specialty: Domain specialty prose injected into generated template guidelines.
// =============================================================================

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// -----------------------------------------------------------------------------

var levelFolderMap = map[string]string{
	"00": "00-Oracle",
	"01": "01-Orchestrator",
	"02": "02-Architect",
	"03": "03-Developer",
	"04": "04-QA",
	"05": "05-FleetArchitect",
	"06": "06-DocMaintainer",
	"07": "07-FleetCommander",
	"08": "08-Purger",
	"09": "09-Sentinel",
	"10": "10-DocIndexer",
	"11": "11-CodeIndexer",
	"12": "12-PatternSentinel",
	"13": "13-Prototyper",
	"14": "14-DebloatSentinel",
}

// -----------------------------------------------------------------------------

func resolveRoleFolder(level string) string {
	if folder, ok := levelFolderMap[level]; ok {
		return folder
	}
	return "03-Developer"
}

// -----------------------------------------------------------------------------

// CreatePersona generates and persists a squad persona definition markdown file.
func (sc *StrategicController) CreatePersona(ctx context.Context, name, level, specialty string) (map[string]interface{}, error) {
	sc.logger.Info("Controller: Creating persona '%s' for level '%s'", name, level)

	folderName := resolveRoleFolder(level)
	titleName := formatTitleName(name)
	pascalCaseName := formatPascalCase(name)

	squadPath := fmt.Sprintf("../07-Core-KMS/Role-Prompts/%s/Squad", folderName)
	var finalPath string
	if _, err := os.Stat(squadPath); err == nil {
		finalPath = filepath.Join(squadPath, pascalCaseName+".md")
	} else {
		finalPath = fmt.Sprintf("../07-Core-KMS/Role-Prompts/%s/%s.md", folderName, pascalCaseName)
	}

	content := fmt.Sprintf(`---
microservice: core-kms-brain
type: governance
status: active
tags:
- '#service/core-kms-brain'
- '#type/governance'
- '#state/active'
- '#zone/3-fleet'
---
# 🛡️ Squad Role: %s

## 🎯 Objective
Execute %s engineering practices for the Bastien-Antigravity ecosystem, ensuring highly reliable, compliant, and performant operations.

## 🛠️ Technical Standards & Coding Rules

### 1. Architectural Integrity
- Ensure all code conforms to the global architecture guidelines.
- Follow the unified triple-block comment standard.

### 2. Specialized Guidelines (%s)
- Implement best practices for %s.
- Maintain clean code structures and zero unhandled exceptions/errors.

---
*Reference: [[Global-Architecture-Rules]], [[07-Configuration-Standard]]*
`, titleName, specialty, specialty, specialty)

	if err := os.WriteFile(finalPath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("failed to write persona file: %w", err)
	}

	sc.logger.Info("Controller: Successfully created persona file: %s", finalPath)
	return map[string]interface{}{
		"status": "success",
		"file":   finalPath,
		"role":   titleName,
	}, nil
}

// -----------------------------------------------------------------------------

func formatTitleName(s string) string {
	parts := strings.Split(s, "-")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}

// -----------------------------------------------------------------------------

func formatPascalCase(s string) string {
	parts := strings.Split(s, "-")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}
