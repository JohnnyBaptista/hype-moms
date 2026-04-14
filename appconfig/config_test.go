package appconfig_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jp/hype-moms/appconfig"
)

func TestDefaultsUsesUserHomeDir(t *testing.T) {
	home, _ := os.UserHomeDir()
	cfg := appconfig.Defaults()
	want := filepath.Join(home, ".config", "hypr", "monitors.conf")
	if cfg.MonitorsConf != want {
		t.Errorf("MonitorsConf = %q, want %q", cfg.MonitorsConf, want)
	}
}

func TestLoadCreatesFileIfMissing(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")

	cfg, err := appconfig.Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.MonitorsConf == "" {
		t.Error("MonitorsConf should not be empty after first load")
	}
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		t.Error("config file should have been created on first load")
	}
}

func TestLoadReadsExistingFile(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")
	os.WriteFile(cfgPath, []byte(`{"monitors_conf": "/custom/monitors.conf"}`), 0644)

	cfg, err := appconfig.Load(cfgPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.MonitorsConf != "/custom/monitors.conf" {
		t.Errorf("MonitorsConf = %q, want /custom/monitors.conf", cfg.MonitorsConf)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".config", "hype-moms", "config.json")
	if got := appconfig.DefaultConfigPath(); got != want {
		t.Errorf("DefaultConfigPath() = %q, want %q", got, want)
	}
}
