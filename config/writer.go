package config

import (
	"os"
	"strings"
)

// Serialize converte HyprConfig de volta em string (conteúdo do arquivo).
// Preserva a ordem e formatação originais — apenas Commented muda.
func Serialize(cfg HyprConfig) (string, error) {
	lines := make([]string, len(cfg.Entries))
	for i, e := range cfg.Entries {
		lines[i] = e.Render()
	}
	return strings.Join(lines, "\n") + "\n", nil
}

// WriteFile serializa o HyprConfig e escreve no caminho dado.
func WriteFile(cfg HyprConfig, path string) error {
	content, err := Serialize(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}
