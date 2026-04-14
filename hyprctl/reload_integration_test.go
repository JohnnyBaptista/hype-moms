//go:build integration

package hyprctl_test

import (
	"testing"

	"github.com/jp/hype-moms/hyprctl"
)

func TestReloadSucceeds(t *testing.T) {
	if err := hyprctl.CheckAvailable(); err != nil {
		t.Skip("hyprctl não disponível")
	}
	if err := hyprctl.Reload(); err != nil {
		t.Errorf("Reload() error: %v", err)
	}
}
