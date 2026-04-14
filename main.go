package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jp/hype-moms/appconfig"
	"github.com/jp/hype-moms/config"
	"github.com/jp/hype-moms/hyprctl"
	"github.com/jp/hype-moms/tui"
)

func main() {
	configPath := flag.String("config", appconfig.DefaultConfigPath(), "caminho para o config.json da ferramenta")
	flag.Parse()

	// 1. Verifica se hyprctl está instalado.
	if err := hyprctl.CheckAvailable(); err != nil {
		fmt.Fprintln(os.Stderr, "erro: hyprctl não encontrado. Instale o Hyprland.")
		os.Exit(1)
	}

	// 2. Carrega a configuração da ferramenta (cria se não existir).
	appCfg, err := appconfig.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao carregar config: %v\n", err)
		os.Exit(1)
	}

	// 3. Lê o monitors.conf.
	data, err := os.ReadFile(appCfg.MonitorsConf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler %s: %v\n", appCfg.MonitorsConf, err)
		os.Exit(1)
	}

	hyprCfg, err := config.Parse(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao parsear monitors.conf: %v\n", err)
		os.Exit(1)
	}

	// 4. Detecta monitores conectados (falha silenciosamente).
	connected, err := hyprctl.Connected()
	if err != nil {
		connected = map[string]bool{}
	}

	// 5. Inicia a TUI.
	m := tui.New(hyprCfg, appCfg.MonitorsConf, connected)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
}
