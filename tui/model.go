package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jp/hype-moms/config"
	"github.com/jp/hype-moms/hyprctl"
)

const statusDuration = 2 * time.Second

type tickMsg time.Time

type Model struct {
	cfg       config.HyprConfig
	confPath  string
	connected map[string]bool
	cursor    int
	status    string
	statusEnd time.Time
}

func New(cfg config.HyprConfig, confPath string, connected map[string]bool) Model {
	return Model{
		cfg:       cfg,
		confPath:  confPath,
		connected: connected,
	}
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch parseKey(msg) {
		case keyUp:
			if m.cursor > 0 {
				m.cursor--
			}
		case keyDown:
			if m.cursor < len(m.cfg.Blocks)-1 {
				m.cursor++
			}
		case keyToggle:
			return m.doToggle()
		case keyReload:
			return m.doReload()
		case keyQuit:
			return m, tea.Quit
		}

	case tickMsg:
		if !m.statusEnd.IsZero() && time.Now().After(m.statusEnd) {
			m.status = ""
			m.statusEnd = time.Time{}
		}
		return m, tick()
	}
	return m, nil
}

func (m Model) doToggle() (tea.Model, tea.Cmd) {
	block := &m.cfg.Blocks[m.cursor]
	block.Toggle(m.cfg.Entries)

	if err := config.WriteFile(m.cfg, m.confPath); err != nil {
		m.setStatus("Erro ao salvar: " + err.Error())
		return m, nil
	}
	if err := hyprctl.Reload(); err != nil {
		m.setStatus("Erro ao recarregar: " + err.Error())
		return m, nil
	}

	action := "ativado"
	if !block.IsActive(m.cfg.Entries) {
		action = "desativado"
	}
	m.setStatus(fmt.Sprintf("Monitor %q %s. Hyprland recarregado.", block.Label, action))
	return m, nil
}

func (m Model) doReload() (tea.Model, tea.Cmd) {
	data, err := os.ReadFile(m.confPath)
	if err != nil {
		m.setStatus("Erro ao ler arquivo: " + err.Error())
		return m, nil
	}
	cfg, err := config.Parse(string(data))
	if err != nil {
		m.setStatus("Erro ao parsear arquivo: " + err.Error())
		return m, nil
	}

	connected, err := hyprctl.Connected()
	if err != nil {
		connected = map[string]bool{}
	}

	m.cfg = cfg
	m.connected = connected
	if m.cursor >= len(m.cfg.Blocks) {
		m.cursor = len(m.cfg.Blocks) - 1
	}
	m.setStatus("Arquivo recarregado.")
	return m, nil
}

func (m *Model) setStatus(s string) {
	m.status = s
	m.statusEnd = time.Now().Add(statusDuration)
}

func (m Model) View() string {
	var sb strings.Builder

	sb.WriteString(titleStyle.Render("hype-moms"))
	sb.WriteString("\n\n")

	for i, block := range m.cfg.Blocks {
		cursor := "  "
		if i == m.cursor {
			cursor = "▶ "
		}

		icon := m.icon(block)
		connStatus := m.connStatus(block.Descriptor)
		state := "off"
		if block.IsActive(m.cfg.Entries) {
			state = "ATIVO"
		}

		label := block.Label
		if label == "" {
			label = block.Descriptor
		}

		line := fmt.Sprintf("%s%s %-30s %-12s %s", cursor, icon, label, connStatus, state)
		if i == m.cursor {
			sb.WriteString(selectedStyle.Render(line))
		} else {
			sb.WriteString(normalStyle.Render(line))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(helpStyle.Render("ENTER toggle · R recarregar · Q sair"))
	sb.WriteString("\n")

	if m.status != "" {
		sb.WriteString(statusStyle.Render(m.status))
		sb.WriteString("\n")
	}

	return sb.String()
}

func (m Model) icon(block config.MonitorBlock) string {
	active := block.IsActive(m.cfg.Entries)
	connected := m.connected[block.Descriptor]

	switch {
	case active && connected:
		return activeIconStyle.Render("●")
	case active && !connected:
		return partialIconStyle.Render("○")
	default:
		return inactiveIconStyle.Render("[ ]")
	}
}

func (m Model) connStatus(desc string) string {
	if m.connected[desc] {
		return "conectado"
	}
	return "--"
}
