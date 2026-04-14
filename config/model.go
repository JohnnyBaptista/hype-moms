package config

type FileEntry struct {
	Raw       string
	Commented bool
}

func (e FileEntry) Render() string {
	if e.Commented {
		return "#" + e.Raw
	}
	return e.Raw
}

type MonitorBlock struct {
	Label         string
	Descriptor    string
	ActiveIdx     int
	DisabledIdx   int
	WorkspaceIdxs []int
}

func (b *MonitorBlock) IsActive(entries []FileEntry) bool {
	if b.ActiveIdx < 0 {
		return false
	}
	return !entries[b.ActiveIdx].Commented
}

func (b *MonitorBlock) Toggle(entries []FileEntry) {
	if b.ActiveIdx < 0 {
		return
	}
	activating := entries[b.ActiveIdx].Commented

	entries[b.ActiveIdx].Commented = !activating
	for _, idx := range b.WorkspaceIdxs {
		entries[idx].Commented = !activating
	}
	if b.DisabledIdx >= 0 {
		entries[b.DisabledIdx].Commented = activating
	}
}

// HyprConfig representa o conteúdo completo do monitors.conf.
type HyprConfig struct {
	Entries []FileEntry
	Blocks  []MonitorBlock
}
