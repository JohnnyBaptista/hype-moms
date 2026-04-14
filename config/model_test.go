package config_test

import (
	"testing"

	"github.com/jp/hype-moms/config"
)

// helper: cria entries e um block com ActiveLine + Workspace + DisabledLine
func makeFullBlock(active bool) ([]config.FileEntry, config.MonitorBlock) {
	entries := []config.FileEntry{
		{Raw: "monitor=desc:FakeMonitor,preferred,auto,auto", Commented: !active},
		{Raw: "workspace=1,monitor:desc:FakeMonitor", Commented: !active},
		{Raw: "monitor=desc:FakeMonitor,disabled", Commented: active},
	}
	block := config.MonitorBlock{
		Label:         "Fake Monitor",
		Descriptor:    "FakeMonitor",
		ActiveIdx:     0,
		WorkspaceIdxs: []int{1},
		DisabledIdx:   2,
	}
	return entries, block
}

func TestFileEntryRenderUncommented(t *testing.T) {
	e := config.FileEntry{Raw: "monitor=desc:X,preferred", Commented: false}
	if got := e.Render(); got != "monitor=desc:X,preferred" {
		t.Errorf("got %q, want %q", got, "monitor=desc:X,preferred")
	}
}

func TestFileEntryRenderCommented(t *testing.T) {
	e := config.FileEntry{Raw: "monitor=desc:X,preferred", Commented: true}
	if got := e.Render(); got != "#monitor=desc:X,preferred" {
		t.Errorf("got %q, want %q", got, "#monitor=desc:X,preferred")
	}
}

func TestFileEntryRenderEmptyComment(t *testing.T) {
	// linha "#" sozinha: Raw="", Commented=true → renderiza "#"
	e := config.FileEntry{Raw: "", Commented: true}
	if got := e.Render(); got != "#" {
		t.Errorf("got %q, want %q", got, "#")
	}
}

func TestIsActiveTrue(t *testing.T) {
	entries, block := makeFullBlock(true)
	if !block.IsActive(entries) {
		t.Error("IsActive() should be true for active monitor")
	}
}

func TestIsActiveFalse(t *testing.T) {
	entries, block := makeFullBlock(false)
	if block.IsActive(entries) {
		t.Error("IsActive() should be false for inactive monitor")
	}
}

func TestIsActiveNoActiveLine(t *testing.T) {
	block := config.MonitorBlock{ActiveIdx: -1}
	if block.IsActive(nil) {
		t.Error("IsActive() should be false when ActiveIdx == -1")
	}
}

func TestToggleDeactivates(t *testing.T) {
	entries, block := makeFullBlock(true) // começa ativo
	block.Toggle(entries)

	if !entries[0].Commented {
		t.Error("ActiveLine deve ser comentada após desativar")
	}
	if !entries[1].Commented {
		t.Error("Workspace deve ser comentada após desativar")
	}
	if entries[2].Commented {
		t.Error("DisabledLine deve ser descomentada após desativar")
	}
}

func TestToggleActivates(t *testing.T) {
	entries, block := makeFullBlock(false) // começa inativo
	block.Toggle(entries)

	if entries[0].Commented {
		t.Error("ActiveLine deve ser descomentada após ativar")
	}
	if entries[1].Commented {
		t.Error("Workspace deve ser descomentada após ativar")
	}
	if !entries[2].Commented {
		t.Error("DisabledLine deve ser comentada após ativar")
	}
}

func TestToggleNoDisabledLine(t *testing.T) {
	// Monitor sem DisabledLine (ex: TV, LG): só alterna a ActiveLine
	entries := []config.FileEntry{
		{Raw: "monitor=desc:TV,preferred,auto,auto", Commented: true},
	}
	block := config.MonitorBlock{
		Descriptor:  "TV",
		ActiveIdx:   0,
		DisabledIdx: -1,
	}
	block.Toggle(entries) // não deve panic
	if entries[0].Commented {
		t.Error("ActiveLine deve ser descomentada após ativar")
	}
	block.Toggle(entries) // volta a comentar
	if !entries[0].Commented {
		t.Error("ActiveLine deve ser comentada após desativar")
	}
}

func TestToggleIsIdempotentDoubleToggle(t *testing.T) {
	entries, block := makeFullBlock(true)
	block.Toggle(entries) // desativa
	block.Toggle(entries) // ativa de volta

	if !block.IsActive(entries) {
		t.Error("dois toggles devem restaurar o estado original")
	}
}
