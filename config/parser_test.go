package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jp/hype-moms/config"
)

func loadFixture(t *testing.T) config.HyprConfig {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "monitors.conf"))
	if err != nil {
		t.Fatalf("cannot read fixture: %v", err)
	}
	cfg, err := config.Parse(string(data))
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	return cfg
}

func TestParseFinds4Blocks(t *testing.T) {
	cfg := loadFixture(t)
	if len(cfg.Blocks) != 4 {
		t.Errorf("got %d blocks, want 4", len(cfg.Blocks))
	}
}

func TestParseDescriptors(t *testing.T) {
	cfg := loadFixture(t)
	want := []string{
		"Samsung Electric Company LF24T35 HX5R801941",
		"LG Electronics IPS234 0x01010101",
		"HB@ HBTV-32D03HD 0x000003E9",
		"Chimei Innolux Corporation 0x14D4",
	}
	for i, block := range cfg.Blocks {
		if block.Descriptor != want[i] {
			t.Errorf("block[%d].Descriptor = %q, want %q", i, block.Descriptor, want[i])
		}
	}
}

func TestParseLabels(t *testing.T) {
	cfg := loadFixture(t)
	want := []string{
		"monitor 24 polegadas",
		"monitor ligia 24 polegadas",
		"TV",
		"Notebook",
	}
	for i, block := range cfg.Blocks {
		if block.Label != want[i] {
			t.Errorf("block[%d].Label = %q, want %q", i, block.Label, want[i])
		}
	}
}

func TestParseSamsungIsActive(t *testing.T) {
	cfg := loadFixture(t)
	samsung := cfg.Blocks[0]
	if !samsung.IsActive(cfg.Entries) {
		t.Error("Samsung should be active")
	}
}

func TestParseLGIsInactive(t *testing.T) {
	cfg := loadFixture(t)
	lg := cfg.Blocks[1]
	if lg.IsActive(cfg.Entries) {
		t.Error("LG should be inactive (commented)")
	}
}

func TestParseTVIsInactive(t *testing.T) {
	cfg := loadFixture(t)
	tv := cfg.Blocks[2]
	if tv.IsActive(cfg.Entries) {
		t.Error("TV should be inactive (commented)")
	}
}

func TestParseChimeiIsActive(t *testing.T) {
	cfg := loadFixture(t)
	chimei := cfg.Blocks[3]
	if !chimei.IsActive(cfg.Entries) {
		t.Error("Chimei should be active")
	}
}

func TestParseSamsungHasWorkspaces(t *testing.T) {
	cfg := loadFixture(t)
	samsung := cfg.Blocks[0]
	if len(samsung.WorkspaceIdxs) != 2 {
		t.Errorf("Samsung should have 2 workspaces, got %d", len(samsung.WorkspaceIdxs))
	}
}

func TestParseSamsungHasDisabledLine(t *testing.T) {
	cfg := loadFixture(t)
	samsung := cfg.Blocks[0]
	if samsung.DisabledIdx < 0 {
		t.Error("Samsung should have a DisabledLine")
	}
}

func TestParseLGHasNoDisabledLine(t *testing.T) {
	cfg := loadFixture(t)
	lg := cfg.Blocks[1]
	if lg.DisabledIdx >= 0 {
		t.Error("LG should not have a DisabledLine")
	}
}

func TestParseTVHasNoDisabledLine(t *testing.T) {
	cfg := loadFixture(t)
	tv := cfg.Blocks[2]
	if tv.DisabledIdx >= 0 {
		t.Error("TV should not have a DisabledLine")
	}
}

func TestParseChimeiHasDisabledLine(t *testing.T) {
	cfg := loadFixture(t)
	chimei := cfg.Blocks[3]
	if chimei.DisabledIdx < 0 {
		t.Error("Chimei should have a DisabledLine")
	}
}

func TestParsePreservesEntryCount(t *testing.T) {
	data, _ := os.ReadFile(filepath.Join("testdata", "monitors.conf"))
	cfg, _ := config.Parse(string(data))

	// O número de entries deve bater com o número de linhas do arquivo
	// (menos a última string vazia do trailing newline)
	lineCount := 0
	for _, c := range string(data) {
		if c == '\n' {
			lineCount++
		}
	}
	if len(cfg.Entries) != lineCount {
		t.Errorf("Entries count = %d, want %d (line count)", len(cfg.Entries), lineCount)
	}
}
