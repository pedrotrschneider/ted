package addons

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"entertainmentdistrict/internal/realdebrid"
)

func TestAIOStreamsRDUsesUniqueFilenameAndPinsVerifiedSize(t *testing.T) {
	s, _, _, v, _, rd := nextFileFixture(t)
	ctx := context.Background()
	source := v.source
	source.VideoSize = 1024 // AIOS may reconstruct a rounded description size.
	source.AIOStreams = &AIOStreamsMetadata{Service: "realdebrid", Type: "debrid"}

	resolved, err := s.resolveRD(ctx, source)
	if err != nil {
		t.Fatal("rounded size prevented exact-file resolution", err)
	}
	if resolved.VideoSize != 1000 || resolved.RDFile == nil || resolved.RDFile.Path != "/episode2.mkv" || resolved.RDFile.Bytes != 1000 {
		t.Fatal("RD's verified file and byte size were not pinned")
	}
	ready, err := s.RD.InAccount(ctx, torrentSelection(source))
	if err != nil || !ready {
		t.Fatal("verified exact file was not recognized in the RD account", err)
	}
	pinned, err := s.resolveRD(ctx, resolved)
	if err != nil || pinned.VideoSize != 1000 || *pinned.RDFile != *resolved.RDFile {
		t.Fatal("renewal lost the verified file pin", err)
	}
	changed := resolved
	changedFile := *resolved.RDFile
	changedFile.Bytes = 1024
	changed.RDFile = &changedFile
	changed.VideoSize = 1024
	if _, _, err := s.RD.ResolveAvailableSelection(ctx, torrentSelection(changed)); !errors.Is(err, realdebrid.ErrMismatch) {
		t.Fatal("AIOS discovery exception weakened a verified file pin", err)
	}
	unnamed := source
	unnamed.Filename, unnamed.FileIndex = "", nil
	if _, err := s.resolveRD(ctx, unnamed); !errors.Is(err, realdebrid.ErrMismatch) {
		t.Fatal("rounded size without file identity was accepted", err)
	}

	// The exception belongs to AIOS discovery hints, not ordinary torrent pins.
	source.AIOStreams = nil
	if _, err := s.resolveRD(ctx, source); !errors.Is(err, realdebrid.ErrMismatch) {
		t.Fatal("ordinary source size mismatch was accepted", err)
	}
	rd.mu.Lock()
	adds, selections := rd.adds, rd.selects
	rd.mu.Unlock()
	if adds != 1 || selections != 1 {
		t.Fatal("resolution changed or duplicated the requested-file selection", adds, selections)
	}
}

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
		if source.FallbackURL != "https://cdn.example/private-file.mkv" {
			t.Fatal("selected add-on URL was not retained privately")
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
