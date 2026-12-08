package addons

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func aioStream(t *testing.T, footer string) map[string]any {
	t.Helper()
	return map[string]any{
		"name": "⚡ 1080p", "description": "Readable release\r\n" + footer + "\r\n",
		"url":           "https://cdn.example/private-file.mkv",
		"behaviorHints": map[string]any{"filename": "episode.mkv", "videoSize": 1234, "bingeGroup": "aiostreams|1080p|release"},
	}
}

func TestAIOStreamsFooterIdentityPriorityAndPrivateMetadata(t *testing.T) {
	hash := strings.Repeat("a", 40)
	footer := "[TED-AIOS:1]|service:realdebrid|cached:true|type:debrid|proxied:false|hash:" + strings.ToUpper(hash)
	for _, titleFallback := range []bool{false, true} {
		wire := aioStream(t, footer)
		if titleFallback {
			wire["title"] = wire["description"]
			delete(wire, "description")
		}
		wire["fileIdx"] = 0
		raw, _ := json.Marshal(wire)
		source, err := parseSource(raw)
		if err != nil || source.InfoHash != hash || source.FileIndex == nil || *source.FileIndex != 0 || source.URL != "" || source.Description != "Readable release" || source.Filename != "episode.mkv" || source.VideoSize != 1234 || source.BingeGroup != "aiostreams|1080p|release" || source.ReleaseKey() == "" {
			t.Fatalf("footer lost identity or public description: %v", err)
		}
		if source.AIOStreams == nil || source.AIOStreams.Cached == nil || !*source.AIOStreams.Cached || source.AIOStreams.Proxied == nil || *source.AIOStreams.Proxied || !source.rdDirectPlay() {
			t.Fatal("cache/proxy states were lost")
		}
		stored, _ := json.Marshal(source)
		var recovered Source
		if json.Unmarshal(stored, &recovered) != nil || recovered.InfoHash != hash || !recovered.rdDirectPlay() || recovered.AIOStreams.Proxied == nil || *recovered.AIOStreams.Proxied {
			t.Fatal("source persistence lost footer fields")
		}
		wire["infoHash"] = strings.Repeat("b", 40)
		raw, _ = json.Marshal(wire)
		explicit, err := parseSource(raw)
		if err != nil || explicit.InfoHash != strings.Repeat("b", 40) {
			t.Fatal("footer overrode explicit torrent identity", err)
		}
	}
}

func TestAIOStreamsFooterRejectsInvalidIdentityAndUnsupportedEntries(t *testing.T) {
	base := "[TED-AIOS:1]|service:realdebrid|cached:true|type:debrid|proxied:false"
	for _, footer := range []string{
		base + "|hash:invalid", base + "|hash:", base + "|cached:false", base + "|private-url:https://example.com/secret",
		strings.Replace(base, "cached:true", "cached:yes", 1), strings.Replace(base, "type:debrid", "type:info", 1),
		strings.Replace(base, "type:debrid", "type:usenet", 1), strings.Replace(base, "[TED-AIOS:1]", "[TED-AIOS:2]", 1),
		strings.Replace(base, "|cached:true", "", 1), base + strings.Repeat("x", 1024),
	} {
		raw, _ := json.Marshal(aioStream(t, footer))
		if _, err := parseSource(raw); err == nil {
			t.Fatal("invalid footer became a playable direct-URL source")
		}
	}
	for _, index := range []int{-1, 20000} {
		wire := aioStream(t, base+"|hash:"+strings.Repeat("a", 40))
		wire["fileIdx"] = index
		raw, _ := json.Marshal(wire)
		if _, err := parseSource(raw); err == nil {
			t.Fatal("footer bypassed file index validation")
		}
	}
}

func TestAIOStreamsLookupStripsFooterAndKeepsHashlessCacheHints(t *testing.T) {
	base := "[TED-AIOS:1]|service:realdebrid|cached:true|type:debrid|proxied:false"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streams := []any{aioStream(t, base+"|hash:"+strings.Repeat("a", 40)), aioStream(t, base), aioStream(t, strings.Replace(base, "cached:true", "cached:false", 1)), aioStream(t, strings.Replace(base, "service:realdebrid", "service:torbox", 1)), aioStream(t, base+"|hash:bad")}
		_ = json.NewEncoder(w).Encode(map[string]any{"streams": streams})
	}))
	defer server.Close()
	s := &Service{http: server.Client()}
	sources, rejected, err := s.fetchStreams(context.Background(), Descriptor{Transport: server.URL + "/manifest.json"}, "episode", "tt0903747:1:1")
	if err != nil || len(sources) != 4 || rejected != 1 {
		t.Fatal("partial lookup discarded supported entries", err, len(sources), rejected)
	}
	for i, source := range sources {
		if source.Description != "Readable release" || source.rdDirectPlay() != (i < 2) {
			t.Fatal("footer escaped or cache badge trusted another service/false status", i)
		}
		if i > 0 && (source.InfoHash != "" || source.URL == "") {
			t.Fatal("cache hint invented hash identity or changed hashless delivery")
		}
	}
	unknown := aioStream(t, strings.Replace(base, "cached:true", "cached:unknown", 1))
	raw, _ := json.Marshal(unknown)
	lightning, err := parseSource(raw)
	if err != nil || !lightning.rdDirectPlay() {
		t.Fatal("scoped lightning fallback was not recognized", err)
	}
	unknown["name"] = "1080p"
	raw, _ = json.Marshal(unknown)
	plain, err := parseSource(raw)
	if err != nil || plain.rdDirectPlay() || plain.AIOStreams.Cached != nil {
		t.Fatal("unknown cache status became cached without a hint", err)
	}
}
