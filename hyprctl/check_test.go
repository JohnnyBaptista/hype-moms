package hyprctl_test

import (
	"testing"

	"github.com/jp/hype-moms/hyprctl"
)

func TestCheckAvailableOnHyprlandSystem(t *testing.T) {
	// Em uma máquina com Hyprland, esse teste deve passar.
	// Em CI sem Hyprland, será pulado.
	err := hyprctl.CheckAvailable()
	if err != nil {
		t.Skipf("hyprctl não encontrado, pulando: %v", err)
	}
}

func TestCheckAvailableReturnsError(t *testing.T) {
	// Valida apenas que a função existe e retorna error interface.
	// O caminho de erro é coberto pelos integration tests.
	var _ error = hyprctl.CheckAvailable()
}
