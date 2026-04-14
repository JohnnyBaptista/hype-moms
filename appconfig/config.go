package appconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	MonitorsConf string `json:"monitors_conf"`
}

func Defaults() Config {
	home, _ := os.UserHomeDir()
	return Config{
		MonitorsConf: filepath.Join(home, ".config", "hypr", "monitors.conf"),
	}
}

func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "hype-moms", "config.json")
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		cfg := Defaults()
		return cfg, save(path, cfg)
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
