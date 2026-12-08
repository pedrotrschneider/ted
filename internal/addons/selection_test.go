package addons

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"entertainmentdistrict/internal/accounts"
	"entertainmentdistrict/internal/catalog"
	"entertainmentdistrict/internal/realdebrid"
)

type failedRDTransport struct {
	calls            atomic.Int64
	entered, release chan struct{}
}

func (f *failedRDTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls.Add(1)
	if f.entered != nil {
		select {
		case f.entered <- struct{}{}:
		default:
		}
		select {
		case <-f.release:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	}
	return &http.Response{StatusCode: 503, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"error":"provider failure"}`)), Request: r}, nil
}

func selectedFallbackFixture(t *testing.T, kind string) (*Service, *accounts.NativeAuth, accounts.NativeGrant, catalog.MediaIdentity, string, *providerFake, *failedRDTransport) {
	t.Helper()
	s, auth, g, v, id, _, provider := nextFileFixtureWithProvider(t)
	media := fixtureMedia
	if kind == "episode" {
		media = catalog.MediaIdentity{Kind: "episode", ID: "tt1234567:1:1"}
	}
	source := v.source
	source.FallbackURL, source.FallbackHeaders = source.URL, source.Headers
	source.URL, source.Headers = "", map[string]string{}
	source.Filename, source.FileIndex, source.VideoSize = "fixture.mp4", nil, 15999
	source.AIOStreams = &AIOStreamsMetadata{Service: "realdebrid", Type: "debrid"}
	raw, _ := json.Marshal(source)
	if _, err := s.pool.Exec(context.Background(), `UPDATE native_addon_sources SET source=$2,media_kind=$3,media_identity=$4 WHERE id=$1`, id, raw, media.Kind, media.ID); err != nil {
		t.Fatal(err)
	}
	provider.mu.Lock()
	provider.infoHash = source.InfoHash
	provider.mu.Unlock()
	rd := &failedRDTransport{}
	s.RD.Client = realdebrid.NewWithHTTPClient("fixture-key", &http.Client{Transport: rd})
	return s, auth, g, media, id, provider, rd
}

func TestSelectedStrategiesUseOriginalURLAndFenceRenewal(t *testing.T) {
	for _, kind := range []string{"movie", "episode"} {
		for _, outcome := range []string{"renew", "changed", "unavailable"} {
			t.Run(kind+"/"+outcome, func(t *testing.T) {
				s, auth, g, media, id, provider, rd := selectedFallbackFixture(t, kind)
				if outcome == "unavailable" {
					provider.mu.Lock()
					provider.expired = true
					provider.mu.Unlock()
				}
				session, err := s.CreateSession(context.Background(), auth, g, media, id)
				wantCalls := int64(1)
				if kind == "episode" {
					wantCalls = 2
				}
				if rd.calls.Load() != wantCalls {
					t.Fatal("wrong series/movie RD strategy sequence", rd.calls.Load())
				}
				if outcome == "unavailable" {
					if !errors.Is(err, ErrPreparation) {
						t.Fatal("final URL failure did not reach the player error boundary", err)
					}
					return
				}
				if err != nil {
					t.Fatal("RD failure blocked the selected add-on URL", err)
				}
				_, p, err := s.playback(context.Background(), g, session.ID)
				if err != nil || p.Source.RDFile != nil || p.Source.InfoHash == "" || p.Source.URL != p.Source.FallbackURL || p.Size != 16000 {
					t.Fatal("fallback lost private transport or file pins", err)
				}
				provider.mu.Lock()
				provider.expired, provider.changed = true, outcome == "changed"
				provider.mu.Unlock()
				r := httptest.NewRequest("GET", session.MediaURL, nil)
				r.Header.Set("Range", "bytes=0-1023")
				w := httptest.NewRecorder()
				err = s.Serve(w, r, g, session.ID)
				if outcome == "changed" {
					if !errors.Is(err, ErrSelection) {
						t.Fatal("renewal accepted changed fallback content", err)
					}
				} else if err != nil || w.Code != 206 || w.Body.Len() != 1024 {
					t.Fatal("same-file URL renewal failed", err, w.Code)
				}
				if rd.calls.Load() != wantCalls {
					t.Fatal("URL renewal switched back to RD")
				}
				var history int
				if err := s.pool.QueryRow(context.Background(), `SELECT count(*) FROM watch_history`).Scan(&history); err != nil || history != 0 {
					t.Fatal("preparation fabricated viewing", err)
				}
			})
		}
	}
}

func TestSelectedFallbackStopsOnCancellationAndRevocation(t *testing.T) {
	for _, revoke := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancelled", true: "revoked"}[revoke], func(t *testing.T) {
			s, auth, g, media, id, provider, rd := selectedFallbackFixture(t, "episode")
			rd.entered, rd.release = make(chan struct{}, 1), make(chan struct{})
			provider.mu.Lock()
			before := provider.requests
			provider.mu.Unlock()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() { _, err := s.CreateSession(ctx, auth, g, media, id); done <- err }()
			select {
			case <-rd.entered:
			case <-time.After(3 * time.Second):
				t.Fatal("RD strategy did not start")
			}
			want := error(context.Canceled)
			if revoke {
				if err := auth.Logout(context.Background(), g, false); err != nil {
					t.Fatal(err)
				}
				want = accounts.ErrUnauthorized
				close(rd.release)
			} else {
				cancel()
			}
			if err := <-done; !errors.Is(err, want) {
				t.Fatal("fallback lost cancellation/authorization", err)
			}
			provider.mu.Lock()
			calls := provider.requests - before
			provider.mu.Unlock()
			if rd.calls.Load() != 1 || calls != 0 {
				t.Fatal("a later strategy ran after authorization/cancellation failure", rd.calls.Load(), calls)
			}
		})
	}
}
