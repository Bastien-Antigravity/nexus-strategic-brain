package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type dummyLogger struct{}

func (d *dummyLogger) Info(format string, args ...interface{})    {}
func (d *dummyLogger) Warning(format string, args ...interface{}) {}
func (d *dummyLogger) Error(format string, args ...interface{})   {}

type mockEvolutionPipeline struct {
	lastPromptName string
	lastPromptPath string
	lastDryRun     bool
}

func (m *mockEvolutionPipeline) RunEvolution(ctx context.Context, promptName, currentPromptPath string, dryRun bool) error {
	m.lastPromptName = promptName
	m.lastPromptPath = currentPromptPath
	m.lastDryRun = dryRun
	return nil
}

func TestController_NilDB_LogMilestone(t *testing.T) {
	// [NEXUS-1] Test that calling LogMilestone with nil DB does not panic
	ctrl := NewStrategicController(nil, &mockEvolutionPipeline{}, &dummyLogger{})
	res, err := ctrl.LogMilestone(context.Background(), "session1", "m1", "action1", "ok")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res["status"] != "success" {
		t.Errorf("expected status 'success', got %v", res["status"])
	}
}

func TestController_ProcessCommand_RunEvolution_DryRunParsing(t *testing.T) {
	// [NEXUS-2] Test that --dry-run is parsed as a flag and not mistaken as promptName
	mockEvol := &mockEvolutionPipeline{}
	ctrl := NewStrategicController(nil, mockEvol, &dummyLogger{})

	// Scenario A: --dry-run only
	_, err := ctrl.ProcessCommand(context.Background(), "run-evolution", []string{"--dry-run"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mockEvol.lastDryRun {
		t.Errorf("expected dryRun to be true")
	}
	if mockEvol.lastPromptName != "Python-Integration-Specialist" {
		t.Errorf("expected default promptName 'Python-Integration-Specialist', got %q", mockEvol.lastPromptName)
	}
	if mockEvol.lastPromptPath != "" {
		t.Errorf("expected empty promptPath, got %q", mockEvol.lastPromptPath)
	}

	// Scenario B: --dry-run with prompt name and path
	mockEvol = &mockEvolutionPipeline{}
	ctrl = NewStrategicController(nil, mockEvol, &dummyLogger{})
	_, err = ctrl.ProcessCommand(context.Background(), "run-evolution", []string{"--dry-run", "CustomPrompt", "/path/to/prompt.md"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mockEvol.lastDryRun {
		t.Errorf("expected dryRun to be true")
	}
	if mockEvol.lastPromptName != "CustomPrompt" {
		t.Errorf("expected 'CustomPrompt', got %q", mockEvol.lastPromptName)
	}
	if mockEvol.lastPromptPath != "/path/to/prompt.md" {
		t.Errorf("expected '/path/to/prompt.md', got %q", mockEvol.lastPromptPath)
	}

	// Scenario C: flags after positional arguments
	mockEvol = &mockEvolutionPipeline{}
	ctrl = NewStrategicController(nil, mockEvol, &dummyLogger{})
	_, err = ctrl.ProcessCommand(context.Background(), "run-evolution", []string{"CustomPrompt", "--dry-run"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mockEvol.lastDryRun {
		t.Errorf("expected dryRun to be true")
	}
	if mockEvol.lastPromptName != "CustomPrompt" {
		t.Errorf("expected 'CustomPrompt', got %q", mockEvol.lastPromptName)
	}
}

func TestParseAntiBacklogAndPatterns(t *testing.T) {
	antiContent := `### 1. Monolithic Router File
Must split large HTTP handlers into focused modules.

---
ignored footer`
	items := parseAntiBacklog(antiContent)
	if len(items) != 1 || items[0].ID != "ANTI-001" || items[0].Title != "Monolithic Router File" {
		t.Fatalf("unexpected anti-backlog items: %+v", items)
	}

	patContent := `- **Cold-Path Validation**: Fail fast during startup before serving traffic.`
	pats := parseStrategicPatterns(patContent)
	if len(pats) != 1 || pats[0].ID != "PAT-001" || pats[0].Title != "Cold-Path Validation" {
		t.Fatalf("unexpected strategic patterns: %+v", pats)
	}
}

func TestCreatePersona_WritesRoleMarkdown(t *testing.T) {
	tmpRoot := t.TempDir()
	squadDir := filepath.Join(tmpRoot, "07-Core-KMS", "Role-Prompts", "03-Developer", "Squad")
	workDir := filepath.Join(tmpRoot, "01-Strategic-Nexus")
	if err := os.MkdirAll(squadDir, 0755); err != nil {
		t.Fatalf("failed to create squad dir: %v", err)
	}
	if err := os.MkdirAll(workDir, 0755); err != nil {
		t.Fatalf("failed to create work dir: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd failed: %v", err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatalf("Chdir failed: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	ctrl := NewStrategicController(nil, &mockEvolutionPipeline{}, &dummyLogger{})
	res, err := ctrl.CreatePersona(context.Background(), "audit-tester", "03", "Go testing")
	if err != nil {
		t.Fatalf("CreatePersona failed: %v", err)
	}

	outPath := filepath.Join(squadDir, "AuditTester.md")
	if _, statErr := os.Stat(outPath); statErr != nil {
		t.Fatalf("expected persona markdown at %s (res=%+v): %v", outPath, res, statErr)
	}
}

