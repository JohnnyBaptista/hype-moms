package hyprctl

import "os/exec"

// Reload executa `hyprctl reload` e retorna erro se falhar.
func Reload() error {
	return exec.Command("hyprctl", "reload").Run()
}
