package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jp/hype-moms/config"
)

func TestSerializeRoundtrip(t *testing.T) {
	// Parse → Serialize deve reproduzir o conteúdo original exatamente.
	data, err := os.ReadFile(filepath.Join("testdata", "monitors.conf"))
	if err != nil {
		t.Fatalf("cannot read fixture: %v", err)
	}
	original := string(data)

	cfg, err := config.Parse(original)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	got, err := config.Serialize(cfg)
	if err != nil {
		t.Fatalf("Serialize() error: %v", err)
	}

	if got != original {
		origLines := strings.Split(original, "\n")
		gotLines := strings.Split(got, "\n")
		for i := 0; i < len(origLines) && i < len(gotLines); i++ {
			if origLines[i] != gotLines[i] {
				t.Errorf("line %d differs:\n  original: %q\n  got:      %q", i+1, origLines[i], gotLines[i])
				break
			}
		}
		if len(origLines) != len(gotLines) {
			t.Errorf("line count: original=%d, got=%d", len(origLines), len(gotLines))
		}
	}
}

func TestSerializeAfterToggle(t *testing.T) {
	// Toggle do Samsung → Serialize → Parse → Samsung deve estar inativo.
	data, _ := os.ReadFile(filepath.Join("testdata", "monitors.conf"))
	cfg, _ := config.Parse(string(data))

	cfg.Blocks[0].Toggle(cfg.Entries) // desativa Samsung

	serialized, err := config.Serialize(cfg)
	if err != nil {
		t.Fatalf("Serialize() error: %v", err)
	}

	cfg2, err := config.Parse(serialized)
	if err != nil {
		t.Fatalf("Parse() after toggle error: %v", err)
	}

	if cfg2.Blocks[0].IsActive(cfg2.Entries) {
		t.Error("Samsung should be inactive after toggle + serialize + parse")
	}
}

func TestWriteToFile(t *testing.T) {
	data, _ := os.ReadFile(filepath.Join("testdata", "monitors.conf"))
	cfg, _ := config.Parse(string(data))

	tmp := t.TempDir()
	outPath := filepath.Join(tmp, "monitors.conf")

	if err := config.WriteFile(cfg, outPath); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	written, _ := os.ReadFile(outPath)
	if string(written) != string(data) {
		t.Error("WriteFile() output differs from original")
	}
}
