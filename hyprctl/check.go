package hyprctl

import (
	"fmt"
	"os/exec"
)

func CheckAvailable() error {
	_, err := exec.LookPath("hyprctl")
	if err != nil {
		return fmt.Errorf("hyprctl não encontrado no PATH: %w", err)
	}
	return nil
}
