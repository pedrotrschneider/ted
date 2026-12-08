package realdebrid

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func TestInspectedResolutionRetainsIdentityAndLinkValidation(t *testing.T) {
	for _, mode := range []string{"valid", "credential", "account", "torrent", "hash", "path", "bytes", "pending", "unselected", "links", "filename", "filesize"} {
		t.Run(mode, func(t *testing.T) {
			want := FileRequest{"123", "T1", strings.Repeat("a", 40), "/movie.mkv", 1000}
			var mu sync.Mutex
			info, unrestricted := 0, 0
			c := fake(t, func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				switch r.URL.Path {
				case "/user":
					fmt.Fprint(w, `{"id":123}`)
				case "/torrents/info/T1":
					info++
					var v map[string]any
					json.Unmarshal([]byte(item("T1")), &v)
					v["hash"] = strings.Repeat("a", 40)
					selected := 1
					if mode == "unselected" {
						selected = 0
					}
					if mode == "pending" {
						v["status"], v["progress"] = "downloading", 0
					}
					v["files"] = []any{
						map[string]any{"id": 1, "path": "/cover.jpeg", "bytes": 50, "selected": 0},
						map[string]any{"id": 9, "path": "/sample.mkv", "bytes": 50, "selected": 1},
						map[string]any{"id": 42, "path": "/movie.mkv", "bytes": 1000, "selected": selected},
					}
					v["links"] = []string{"https://real-debrid.com/d/sample", "https://real-debrid.com/d/private-movie"}
					if mode == "links" {
						v["links"] = []string{}
					}
					json.NewEncoder(w).Encode(v)
				case "/unrestrict/link":
					unrestricted++
					r.ParseForm()
					if r.Form.Get("link") != "https://real-debrid.com/d/private-movie" {
						t.Error("selected file/link association changed")
					}
					name, size := "movie.mkv", 1000
					if mode == "filename" {
						name = "sample.mkv"
					}
					if mode == "filesize" {
						size = 999
					}
					json.NewEncoder(w).Encode(map[string]any{"download": "https://fixture.download.real-debrid.com/private", "filename": name, "filesize": size})
				default:
					t.Error("unexpected provider request", r.URL.Path)
					w.WriteHeader(500)
				}
			})
			ctx := context.Background()
			inspection, err := c.inspectTorrent(ctx, "T1")
			if err != nil {
				t.Fatal(err)
			}
			client := c
			switch mode {
			case "credential":
				copy := *c
				copy.key = "different-key"
				client = &copy
			case "account":
				want.AccountID = "456"
			case "torrent":
				want.TorrentID = "T2"
			case "hash":
				want.Hash = strings.Repeat("b", 40)
			case "path":
				want.Path = "/different.mkv"
			case "bytes":
				want.Bytes = 1001
			}
			result, err := client.resolveInspectedFile(ctx, want, inspection)
			expected := ErrMismatch
			if mode == "pending" || mode == "unselected" {
				expected = ErrPending
			}
			if mode == "links" {
				expected = ErrIncomplete
			}
			if mode == "valid" {
				if err != nil || result.Bytes != 1000 {
					t.Fatal("valid current inspection did not resolve", err)
				}
			} else if !errors.Is(err, expected) {
				t.Fatal("inspection weakened validation", err)
			}
			mu.Lock()
			wantUnrestrict := 0
			if mode == "valid" || mode == "filename" || mode == "filesize" {
				wantUnrestrict = 1
			}
			if info != 1 || unrestricted != wantUnrestrict {
				t.Error("redundant info read or invalid unrestrict", info, unrestricted)
			}
			mu.Unlock()
			public, _ := json.Marshal(inspection.detail)
			private, _ := json.Marshal(inspection)
			if strings.Contains(string(public)+string(private)+fmt.Sprintf("%#v", inspection), "private-movie") {
				t.Fatal("private inspection links escaped serialization/log redaction")
			}
		})
	}
}

func TestSelectionRequiresPostSelectionInfoAndIndependentResolutionReadsAgain(t *testing.T) {
	want := FileRequest{"123", "T1", strings.Repeat("a", 40), "/movie.mkv", 1000}
	var mu sync.Mutex
	selected, changed := false, false
	info, unrestricted := 0, 0
	c := fake(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/user":
			fmt.Fprint(w, `{"id":123}`)
		case "/torrents/selectFiles/T1":
			r.ParseForm()
			if r.Form.Get("files") != "42" {
				t.Error("incorrect file selected")
			}
			selected = true
			w.WriteHeader(204)
		case "/torrents/info/T1":
			info++
			var v map[string]any
			json.Unmarshal([]byte(item("T1")), &v)
			v["hash"] = want.Hash
			flag, size := 0, 1000
			if selected {
				flag = 1
			} else {
				v["status"], v["progress"] = "waiting_files_selection", 0
			}
			if changed {
				size = 2000
			}
			v["files"] = []any{map[string]any{"id": 42, "path": "/movie.mkv", "bytes": size, "selected": flag}}
			v["links"] = []string{"https://real-debrid.com/d/private-movie"}
			json.NewEncoder(w).Encode(v)
		case "/unrestrict/link":
			unrestricted++
			fmt.Fprint(w, `{"download":"https://fixture.download.real-debrid.com/private","filename":"movie.mkv","filesize":1000}`)
		default:
			t.Error("unexpected provider request", r.URL.Path)
			w.WriteHeader(500)
		}
	})
	ctx := context.Background()
	before, err := c.inspectTorrent(ctx, want.TorrentID)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.selectFile(ctx, before.detail, want); err != nil {
		t.Fatal(err)
	}
	if _, err = c.resolveInspectedFile(ctx, want, before); !errors.Is(err, ErrPending) {
		t.Fatal("pre-selection inspection was treated as ready", err)
	}
	after, err := c.inspectTorrent(ctx, want.TorrentID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.resolveInspectedFile(ctx, want, after); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	changed = true
	mu.Unlock()
	if _, err = c.ResolveFile(ctx, want); !errors.Is(err, ErrMismatch) {
		t.Fatal("independent resolution reused old metadata", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if info != 3 || unrestricted != 1 {
		t.Fatal("unexpected selection/resolution reads", info, unrestricted)
	}
}
