package hyprctl_test

import (
	"testing"

	"github.com/jp/hype-moms/hyprctl"
)

func TestConnectedFromJSON(t *testing.T) {
	input := `[
		{"description": "Samsung Electric Company LF24T35 HX5R801941", "name": "HDMI-A-1"},
		{"description": "Chimei Innolux Corporation 0x14D4", "name": "eDP-1"}
	]`

	connected, err := hyprctl.ConnectedFromJSON([]byte(input))
	if err != nil {
		t.Fatalf("ConnectedFromJSON() error: %v", err)
	}
	if !connected["Samsung Electric Company LF24T35 HX5R801941"] {
		t.Error("Samsung should be in connected map")
	}
	if !connected["Chimei Innolux Corporation 0x14D4"] {
		t.Error("Chimei should be in connected map")
	}
	if connected["LG Electronics IPS234 0x01010101"] {
		t.Error("LG should not be in connected map")
	}
}

func TestConnectedFromJSONEmpty(t *testing.T) {
	connected, err := hyprctl.ConnectedFromJSON([]byte(`[]`))
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(connected) != 0 {
		t.Errorf("expected empty map, got %v", connected)
	}
}
