package core

// =============================================================================
// ESSENTIAL PROCESS:
// Parses Obsidian Strategic-Nexus governance documents (Anti-Backlog.md,
// Strategic-Patterns.md, and STRAT-*.md archive audits) and synchronizes
// normalized DecisionItem records into PostgreSQL.
// Failure Policy: Log WARNING and continue on missing files or individual upsert failures.
//
// DATA FLOW:
// 1. Read markdown artifacts under <vaultRoot>/01-Strategic-Nexus/.
// 2. Parse structured sections into []models.DecisionItem.
// 3. Upsert parsed records into interfaces.DecisionStore (when configured).
//
// KEY PARAMETERS:
// - vaultRoot: Root obsidian-brain vault path containing 01-Strategic-Nexus.
// =============================================================================

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Bastien-Antigravity/strategic-nexus/src/models"
)

// -----------------------------------------------------------------------------

// SyncStrategicMemory parses Obsidian strategic artifacts and upserts them into PostgreSQL.
func (sc *StrategicController) SyncStrategicMemory(ctx context.Context, vaultRoot string) (map[string]interface{}, error) {
	sc.logger.Info("Controller: Syncing strategic memory from vault at '%s'", vaultRoot)

	antiBacklogPath := filepath.Join(vaultRoot, "01-Strategic-Nexus", "Anti-Backlog.md")
	patternsPath := filepath.Join(vaultRoot, "01-Strategic-Nexus", "Strategic", "Strategic-Patterns.md")
	archiveDir := filepath.Join(vaultRoot, "01-Strategic-Nexus", "archive")

	count := 0

	upsertItems := func(items []models.DecisionItem, label string) {
		for _, item := range items {
			if sc.db == nil {
				continue
			}
			if err := sc.db.UpsertDecision(ctx, item.ID, item.Title, item.Category, item.Content); err != nil {
				sc.logger.Warning("Failed to upsert %s item %s: %v", label, item.ID, err)
			} else {
				count++
			}
		}
	}

	if data, err := os.ReadFile(antiBacklogPath); err == nil {
		upsertItems(parseAntiBacklog(string(data)), "anti-backlog")
	} else {
		sc.logger.Warning("Anti-Backlog.md not found or unreadable at %s: %v", antiBacklogPath, err)
	}

	if data, err := os.ReadFile(patternsPath); err == nil {
		upsertItems(parseStrategicPatterns(string(data)), "pattern")
	} else {
		sc.logger.Warning("Strategic-Patterns.md not found or unreadable at %s: %v", patternsPath, err)
	}

	stratFiles, _ := filepath.Glob(filepath.Join(archiveDir, "STRAT-*.md"))
	reID := regexp.MustCompile(`STRAT-\d+`)

	for _, file := range stratFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		content := string(data)
		filename := filepath.Base(file)

		idMatch := reID.FindString(filename)
		if idMatch == "" {
			idMatch = reID.FindString(content)
		}
		if idMatch == "" {
			idMatch = "STRAT-UNKNOWN"
		}

		title := "Strategic Audit"
		for _, line := range strings.Split(content, "\n") {
			if strings.HasPrefix(line, "# ") {
				tLine := strings.TrimSpace(strings.TrimPrefix(line, "# "))
				tLine = strings.TrimPrefix(tLine, "👁️ ")
				title = tLine
				break
			}
		}

		cleanContent := content
		if strings.HasPrefix(content, "---") {
			parts := strings.SplitN(content, "---", 3)
			if len(parts) >= 3 {
				cleanContent = strings.TrimSpace(parts[2])
			}
		}

		if sc.db != nil {
			if err := sc.db.UpsertDecision(ctx, idMatch, title, "audit", cleanContent); err != nil {
				sc.logger.Warning("Failed to upsert audit %s: %v", idMatch, err)
			} else {
				count++
			}
		}
	}

	return map[string]interface{}{
		"status":             "success",
		"items_synchronized": count,
	}, nil
}

// -----------------------------------------------------------------------------

func parseAntiBacklog(content string) []models.DecisionItem {
	var items []models.DecisionItem
	var currentItem *models.DecisionItem
	var itemContent []string

	reHeader := regexp.MustCompile(`^###\s+\d+\.\s+(.*)`)

	for _, line := range strings.Split(content, "\n") {
		if match := reHeader.FindStringSubmatch(line); len(match) > 1 {
			if currentItem != nil {
				currentItem.Content = strings.TrimSpace(strings.Join(itemContent, "\n"))
				items = append(items, *currentItem)
			}
			currentItem = &models.DecisionItem{
				Title:    strings.TrimSpace(match[1]),
				Category: "anti-backlog",
			}
			itemContent = []string{}
		} else if currentItem != nil {
			if strings.HasPrefix(line, "---") {
				currentItem.Content = strings.TrimSpace(strings.Join(itemContent, "\n"))
				items = append(items, *currentItem)
				currentItem = nil
			} else {
				itemContent = append(itemContent, line)
			}
		}
	}
	if currentItem != nil {
		currentItem.Content = strings.TrimSpace(strings.Join(itemContent, "\n"))
		items = append(items, *currentItem)
	}

	for i := range items {
		items[i].ID = fmt.Sprintf("ANTI-%03d", i+1)
	}
	return items
}

// -----------------------------------------------------------------------------

func parseStrategicPatterns(content string) []models.DecisionItem {
	var items []models.DecisionItem
	rePattern := regexp.MustCompile(`^\s*-\s*\*\*([^*]+)\*\*:\s*(.*)`)

	index := 1
	for _, line := range strings.Split(content, "\n") {
		if match := rePattern.FindStringSubmatch(line); len(match) > 2 {
			items = append(items, models.DecisionItem{
				ID:       fmt.Sprintf("PAT-%03d", index),
				Title:    strings.TrimSpace(match[1]),
				Category: "pattern",
				Content:  strings.TrimSpace(match[2]),
			})
			index++
		}
	}
	return items
}
