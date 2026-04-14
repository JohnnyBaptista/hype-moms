package hyprctl

import (
	"encoding/json"
	"os/exec"
)

type hyprMonitor struct {
	Description string `json:"description"`
	Name        string `json:"name"`
}

// ConnectedFromJSON parseia o output de `hyprctl monitors -j`
// e retorna um map de descriptor → true para monitores conectados.
func ConnectedFromJSON(data []byte) (map[string]bool, error) {
	var monitors []hyprMonitor
	if err := json.Unmarshal(data, &monitors); err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(monitors))
	for _, m := range monitors {
		result[m.Description] = true
	}
	return result, nil
}

// Connected chama `hyprctl monitors -j` e retorna os descritores conectados.
func Connected() (map[string]bool, error) {
	out, err := exec.Command("hyprctl", "monitors", "-j").Output()
	if err != nil {
		return nil, err
	}
	return ConnectedFromJSON(out)
}
