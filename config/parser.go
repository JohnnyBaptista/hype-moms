package config

import (
	"strings"
)

// entryMeta holds classification data for a single FileEntry.
type entryMeta struct {
	desc string
	kind string // "monitor-active", "monitor-disabled", "workspace", "other"
}

// Parse lê o conteúdo de um monitors.conf e retorna um HyprConfig.
func Parse(content string) (HyprConfig, error) {
	rawLines := strings.Split(content, "\n")
	// Remove o último elemento vazio gerado pelo trailing newline.
	if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
		rawLines = rawLines[:len(rawLines)-1]
	}

	entries := make([]FileEntry, len(rawLines))
	for i, line := range rawLines {
		entries[i] = parseLine(line)
	}

	metas := make([]entryMeta, len(entries))
	var descOrder []string
	descSeen := map[string]bool{}

	for i, e := range entries {
		raw := e.Raw
		if desc, ok := extractMonitorDesc(raw); ok {
			metas[i].desc = desc
			if isDisabled(raw) {
				metas[i].kind = "monitor-disabled"
			} else {
				metas[i].kind = "monitor-active"
			}
			if !descSeen[desc] {
				descOrder = append(descOrder, desc)
				descSeen[desc] = true
			}
		} else if desc, ok := extractWorkspaceDesc(raw); ok {
			metas[i].desc = desc
			metas[i].kind = "workspace"
		} else {
			metas[i].kind = "other"
		}
	}

	// Monta os blocos e marca quais índices pertencem a cada bloco.
	inBlock := make(map[int]bool)
	blocks := make([]MonitorBlock, 0, len(descOrder))

	for _, desc := range descOrder {
		block := MonitorBlock{
			Descriptor:  desc,
			ActiveIdx:   -1,
			DisabledIdx: -1,
		}
		firstIdx := -1

		for i, m := range metas {
			if m.desc != desc {
				continue
			}
			inBlock[i] = true
			if firstIdx < 0 {
				firstIdx = i
			}
			switch m.kind {
			case "monitor-active":
				block.ActiveIdx = i
			case "monitor-disabled":
				block.DisabledIdx = i
			case "workspace":
				block.WorkspaceIdxs = append(block.WorkspaceIdxs, i)
			}
		}

		if firstIdx >= 0 {
			block.Label = findLabel(entries, metas, firstIdx, inBlock)
		}
		blocks = append(blocks, block)
	}

	return HyprConfig{Entries: entries, Blocks: blocks}, nil
}

// parseLine converte uma linha raw em FileEntry.
// Remove apenas o primeiro '#' (se houver) e armazena em Raw.
func parseLine(line string) FileEntry {
	if strings.HasPrefix(line, "#") {
		return FileEntry{Raw: line[1:], Commented: true}
	}
	return FileEntry{Raw: line, Commented: false}
}

// findLabel varre para trás a partir de fromIdx procurando comentários de label.
// Considera label: linha comentada, kind=="other", Raw não-vazio após trim.
// Para ao encontrar linha vazia, linha não-comentada, ou linha já em outro bloco.
func findLabel(entries []FileEntry, metas []entryMeta, fromIdx int, inBlock map[int]bool) string {
	var parts []string
	for i := fromIdx - 1; i >= 0; i-- {
		if inBlock[i] {
			break
		}
		e := entries[i]
		if metas[i].kind != "other" {
			break
		}
		if !e.Commented {
			break
		}
		trimmed := strings.TrimSpace(e.Raw)
		if trimmed == "" {
			break
		}
		parts = append([]string{trimmed}, parts...)
		inBlock[i] = true
	}
	return strings.Join(parts, " ")
}

func extractMonitorDesc(raw string) (string, bool) {
	const prefix = "monitor=desc:"
	if !strings.HasPrefix(raw, prefix) {
		return "", false
	}
	rest := raw[len(prefix):]
	idx := strings.Index(rest, ",")
	if idx < 0 {
		return strings.TrimSpace(rest), true
	}
	return strings.TrimSpace(rest[:idx]), true
}

func extractWorkspaceDesc(raw string) (string, bool) {
	const needle = "monitor:desc:"
	if !strings.HasPrefix(raw, "workspace=") {
		return "", false
	}
	idx := strings.Index(raw, needle)
	if idx < 0 {
		return "", false
	}
	rest := raw[idx+len(needle):]
	end := strings.Index(rest, ",")
	if end < 0 {
		return strings.TrimSpace(rest), true
	}
	return strings.TrimSpace(rest[:end]), true
}

func isDisabled(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	return strings.HasSuffix(trimmed, ",disabled") ||
		strings.HasSuffix(trimmed, ", disabled")
}
