package addons

import (
	"regexp"
	"strings"
)

// AIOStreamsMetadata is private source data, not a client payload. Cache/proxy
// hints do not authorize playback or prove account-owned selected-file readiness.
type AIOStreamsMetadata struct {
	Service string `json:"service"`
	Type    string `json:"type"`
	Cached  *bool  `json:"cached,omitempty"`
	Proxied *bool  `json:"proxied,omitempty"`
}

var aioStreamsIdentifier = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

// Parse only the reserved final line. A malformed/unsupported footer rejects
// this entry rather than leaking machine data or falling back to another file.
func parseAIOStreamsFooter(description string) (string, string, *AIOStreamsMetadata, error) {
	end := strings.TrimRight(description, "\r\n \t")
	start := strings.LastIndexByte(end, '\n') + 1
	line := strings.TrimSpace(end[start:])
	if !strings.HasPrefix(line, "[TED-AIOS:") {
		return description, "", nil, nil
	}
	parts := strings.Split(line, "|")
	if len(line) > 1024 || parts[0] != "[TED-AIOS:1]" || len(parts) < 4 || len(parts) > 6 {
		return "", "", nil, ErrIncomplete
	}
	metadata := &AIOStreamsMetadata{}
	seen := map[string]bool{}
	hash := ""
	for _, part := range parts[1:] {
		key, value, ok := strings.Cut(part, ":")
		if !ok || seen[key] {
			return "", "", nil, ErrIncomplete
		}
		seen[key] = true
		switch key {
		case "service", "type":
			if !aioStreamsIdentifier.MatchString(value) {
				return "", "", nil, ErrIncomplete
			}
			if value == "unknown" {
				value = ""
			}
			if key == "service" {
				metadata.Service = value
			} else {
				metadata.Type = value
			}
		case "cached", "proxied":
			var flag *bool
			switch value {
			case "true", "false":
				v := value == "true"
				flag = &v
			case "unknown":
			default:
				return "", "", nil, ErrIncomplete
			}
			if key == "cached" {
				metadata.Cached = flag
			} else {
				metadata.Proxied = flag
			}
		case "hash":
			hash = strings.ToLower(value)
			if !torrentHash.MatchString(hash) {
				return "", "", nil, ErrIncomplete
			}
		default:
			return "", "", nil, ErrIncomplete
		}
	}
	if !seen["service"] || !seen["cached"] || !seen["type"] {
		return "", "", nil, ErrIncomplete
	}
	switch metadata.Type {
	case "", "debrid", "http", "live", "p2p":
	default:
		return "", "", nil, ErrUnsupported
	}
	return strings.TrimRight(end[:start], "\r\n"), hash, metadata, nil
}

func (s Source) rdDirectPlay() bool {
	return s.InfoHash != "" || s.AIOStreams != nil && s.AIOStreams.Service == "realdebrid" &&
		s.AIOStreams.Type == "debrid" && s.AIOStreams.Cached != nil && *s.AIOStreams.Cached
}
