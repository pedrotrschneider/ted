package realdebrid

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestVideoSelectionExcludesExtrasAndFallsBackToExactFile(t *testing.T) {
	for _, state := range []string{"downloaded", "downloading", "error", "archive"} {
		t.Run(state, func(t *testing.T) {
			s, _, _ := newInventoryFixture(t, 0)
			hash := strings.Repeat("e", 40)
			var mu sync.Mutex
			adds, info := 0, 0
			selection := map[string]string{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				torrent := func(id string) map[string]any { v := wireTorrent(testTorrent(id)); v["hash"] = hash; return v }
				switch {
				case r.URL.Path == "/user":
					w.Write([]byte(`{"id":1}`))
				case r.URL.Path == "/torrents":
					rows := []any{}
					if adds > 0 {
						rows = append(rows, torrent("PACK"))
					}
					if adds > 1 {
						rows = append(rows, torrent("FILE"))
					}
					if adds > 0 && state == "downloading" {
						rows = append(rows, torrent("ORIGINAL"))
					}
					w.Header().Set("X-Total-Count", strconv.Itoa(len(rows)))
					json.NewEncoder(w).Encode(rows)
				case r.URL.Path == "/torrents/addMagnet":
					adds++
					id := "PACK"
					if adds > 1 {
						id = "FILE"
					}
					w.WriteHeader(201)
					json.NewEncoder(w).Encode(map[string]string{"id": id})
				case strings.HasPrefix(r.URL.Path, "/torrents/selectFiles/"):
					id := strings.TrimPrefix(r.URL.Path, "/torrents/selectFiles/")
					r.ParseForm()
					files := r.Form.Get("files")
					if id == "PACK" && files != "1,2" || id == "FILE" && files != "2" {
						t.Error("wrong video or exact-file selection", id, files)
					}
					selection[id] = files
					w.WriteHeader(204)
				case strings.HasPrefix(r.URL.Path, "/torrents/info/"):
					info++
					id := strings.TrimPrefix(r.URL.Path, "/torrents/info/")
					v := torrent(id)
					one, two := 0, 0
					links := []string{}
					if selection[id] != "" || id == "ORIGINAL" {
						two = 1
						links = []string{"https://real-debrid.com/d/" + id + "-2"}
						if id == "PACK" || id == "ORIGINAL" {
							one = 1
							links = append([]string{"https://real-debrid.com/d/PACK-1"}, links...)
							if state == "archive" {
								links = []string{"https://real-debrid.com/d/archive"}
							}
							if state == "downloading" || state == "error" {
								v["status"], v["progress"] = state, 0
							}
						}
					} else {
						v["status"], v["progress"] = "waiting_files_selection", 0
					}
					v["files"] = []any{
						map[string]any{"id": 1, "path": "/ep1.MKV", "bytes": 1000, "selected": one},
						map[string]any{"id": 2, "path": "/ep2.mkv", "bytes": 1000, "selected": two},
						map[string]any{"id": 3, "path": "/cover.jpeg", "bytes": 100, "selected": 0},
						map[string]any{"id": 4, "path": "/readme.nfo", "bytes": 10, "selected": 0},
						map[string]any{"id": 5, "path": "/ep2.srt", "bytes": 10, "selected": 0},
					}
					v["links"] = links
					json.NewEncoder(w).Encode(v)
				case r.URL.Path == "/unrestrict/link":
					r.ParseForm()
					filename := "ep2.mkv"
					if strings.HasSuffix(r.Form.Get("link"), "/PACK-1") {
						filename = "ep1.MKV"
					}
					if strings.HasSuffix(r.Form.Get("link"), "/archive") {
						filename = "pack.rar"
					}
					json.NewEncoder(w).Encode(map[string]any{"download": "https://fixture.download.real-debrid.com/media", "filename": filename, "filesize": 1000})
				default:
					t.Error("unexpected provider request", r.URL.Path)
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			s.Client.base = server.URL + "/"
			want := TorrentSelection{Hash: hash, Filename: "ep2.mkv", Bytes: 1000}
			file, _, err := s.ResolveVideoSelection(context.Background(), want)
			if state == "downloaded" {
				if err != nil || file.TorrentID != "PACK" {
					t.Fatal("video pack did not resolve", err)
				}
				mu.Lock()
				if info != 2 || adds != 1 {
					t.Error("new pack did not reuse its post-selection inspection", info, adds)
				}
				mu.Unlock()
				next, _, nextErr := s.ResolveVideoSelection(context.Background(), TorrentSelection{Hash: hash, Filename: "ep1.MKV", Bytes: 1000})
				if nextErr != nil || next.TorrentID != "PACK" || next.Path != "/ep1.MKV" {
					t.Fatal("next episode did not reuse the ready video pack", nextErr)
				}
				mu.Lock()
				if info != 3 || adds != 1 {
					t.Error("ready pack required another add or redundant metadata read", info, adds)
				}
				mu.Unlock()
			} else {
				expected := ErrPending
				if state == "error" {
					expected = ErrRejected
				}
				if state == "archive" {
					expected = ErrArchive
				}
				if !errors.Is(err, expected) {
					t.Fatal("wrong pack failure", err)
				}
				file, _, err = s.ResolveSelection(context.Background(), want)
				if err != nil || file.TorrentID != "FILE" {
					t.Fatal("exact-file fallback failed", err)
				}
			}
			if file.Path != "/ep2.mkv" || file.Bytes != 1000 {
				t.Fatal("fallback changed the selected file")
			}
			mu.Lock()
			if selection["PACK"] != "1,2" || state != "downloaded" && selection["FILE"] != "2" || adds > 2 {
				t.Error("selection or ownership was not preserved", selection, adds)
			}
			mu.Unlock()
		})
	}
}
