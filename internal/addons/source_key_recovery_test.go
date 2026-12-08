package addons

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestOldDownloadKeyRequiresRetainedHashFileAndAccountMediaScope(t *testing.T) {
	s, auth, g, remote, _ := fixture(t)
	ctx := context.Background()
	hash := strings.Repeat("a", 40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"streams": []any{map[string]any{"infoHash": hash, "behaviorHints": map[string]any{"bingeGroup": "torrentio|" + hash, "filename": "episode.mkv", "videoSize": 1000}}}})
	}))
	defer server.Close()
	raw := descriptorRaw(server.URL)
	d, e := parseDescriptor(raw)
	if e != nil {
		t.Fatal(e)
	}
	remote.collection = []json.RawMessage{raw}
	s.http = server.Client()
	for _, v := range []struct{ key, group, kind, id string }{{strings.Repeat("b", 64), "torrentio|" + hash, "movie", "tt1234567"}, {strings.Repeat("c", 64), "torrentio|" + strings.Repeat("d", 40), "movie", "tt1234567"}, {strings.Repeat("e", 64), "torrentio|" + hash, "episode", "tt1234567:1:1"}} {
		old, _ := json.Marshal(Source{URL: "https://example.com/old-private-link", Filename: "episode.mkv", VideoSize: 1000, BingeGroup: v.group})
		if _, e = s.pool.Exec(ctx, `INSERT INTO native_addon_sources(user_id,provider_id,account_id,account_updated_at,media_kind,media_identity,addon_key,descriptor,source,shared_source_key) SELECT $1,a.id,a.account_id,a.updated_at,$2,$3,$4,$5,$6,$7 FROM server_addon_accounts a WHERE a.active`, g.User.ID, v.kind, v.id, d.Key(), raw, old, v.key); e != nil {
			t.Fatal(e)
		}
	}
	page, e := s.SelectedSources(ctx, auth, g, mediaIdentity("movie", "tt1234567"), "")
	if e != nil || len(page.Sources) != 1 {
		t.Fatal(e)
	}
	keys := page.Sources[0].PreviousKeys
	if !slices.Contains(keys, strings.Repeat("b", 64)) || slices.Contains(keys, strings.Repeat("c", 64)) || slices.Contains(keys, strings.Repeat("e", 64)) {
		t.Fatal("selection recovery changed a release or media scope", keys)
	}
	public, _ := json.Marshal(page)
	if strings.Contains(string(public), hash) || strings.Contains(string(public), "old-private-link") {
		t.Fatal("private source provenance escaped")
	}
}

func TestAIOStreamsStoredFooterRecoveryAndPublicDescription(t *testing.T) {
	for _, identified := range []bool{true, false} {
		t.Run(fmt.Sprint(identified), func(t *testing.T) {
			s, auth, g, remote, _ := fixture(t)
			ctx := context.Background()
			footer := "[TED-AIOS:1]|service:realdebrid|cached:true|type:debrid|proxied:false"
			if identified {
				footer += "|hash:" + strings.Repeat("a", 40)
			}
			wire := aioStream(t, footer)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"streams": []any{wire}})
			}))
			defer server.Close()
			raw := descriptorRaw(server.URL)
			d, err := parseDescriptor(raw)
			if err != nil {
				t.Fatal(err)
			}
			remote.collection = []json.RawMessage{raw}
			s.http = server.Client()
			old := Source{URL: wire["url"].(string), Name: wire["name"].(string), Description: wire["description"].(string), Filename: "episode.mkv", VideoSize: 1234, BingeGroup: "aiostreams|1080p|release", Headers: map[string]string{}}
			oldKey, _, _ := sharedKeys(d, old, fixtureMedia)
			for _, otherMedia := range []bool{false, true} {
				kind, id, key := "movie", fixtureMedia.ID, oldKey
				if otherMedia {
					kind, id, key = "episode", "tt1234567:1:1", strings.Repeat("c", 64)
				}
				stored, _ := json.Marshal(old)
				if _, err = s.pool.Exec(ctx, `INSERT INTO native_addon_sources(user_id,provider_id,account_id,account_updated_at,media_kind,media_identity,addon_key,descriptor,source,shared_source_key) SELECT $1,a.id,a.account_id,a.updated_at,$2,$3,$4,$5,$6,$7 FROM server_addon_accounts a WHERE a.active`, g.User.ID, kind, id, d.Key(), raw, stored, key); err != nil {
					t.Fatal(err)
				}
			}
			page, err := s.SelectedSources(ctx, auth, g, fixtureMedia, "")
			if err != nil || len(page.Sources) != 1 {
				t.Fatal("footer source lookup failed", err)
			}
			choice := page.Sources[0]
			if choice.Description != "Readable release" || !choice.RDDirect || choice.InRDAccount || !slices.Contains(choice.PreviousKeys, oldKey) || slices.Contains(choice.PreviousKeys, strings.Repeat("c", 64)) {
				t.Fatal("footer/recovery changed public source or account scope")
			}
			public, _ := json.Marshal(page)
			if strings.Contains(string(public), "TED-AIOS") || strings.Contains(string(public), strings.Repeat("a", 40)) || strings.Contains(string(public), "private-file") {
				t.Fatal("private footer or source data escaped in client results")
			}
		})
	}
}
