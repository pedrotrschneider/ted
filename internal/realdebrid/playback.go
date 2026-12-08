package realdebrid

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"
)

var ErrPending = errors.New("RD source is not ready")
var ErrMismatch = errors.New("RD source identity does not match saved mapping")
var ErrArchive = errors.New("RD returned an archive instead of individual media files")

// Resolved never crosses a public JSON boundary. The URL is a secret.
type Resolved struct {
	URL      string `json:"-"`
	Bytes    int64  `json:"bytes"`
	Filename string `json:"filename"`
}
type FileRequest struct {
	AccountID, TorrentID, Hash, Path string
	Bytes                            int64
}

func (c *Client) ResolveFile(ctx context.Context, want FileRequest) (Resolved, error) {
	if c.store != nil {
		v, err := c.Snapshot(ctx)
		if err != nil {
			return Resolved{}, err
		}
		return v.ResolveFile(ctx, want)
	}
	if err := c.authorizeFileRequest(ctx, want); err != nil {
		return Resolved{}, err
	}
	inspection, err := c.inspectTorrent(ctx, want.TorrentID)
	if err != nil {
		return Resolved{}, err
	}
	return c.resolveAuthorizedFile(ctx, want, inspection)
}

func (c *Client) authorizeFileRequest(ctx context.Context, want FileRequest) error {
	account, err := c.AccountID(ctx)
	if err != nil {
		return err
	}
	if account != want.AccountID {
		return ErrMismatch
	}
	if !idPattern.MatchString(want.TorrentID) || !hashPattern.MatchString(want.Hash) || want.Bytes <= 0 {
		return ErrInvalid
	}
	return nil
}

// Reuse only the current live inspection, replacing it after any selection.
// Independent resolution/renewal uses ResolveFile and reads RD again.
func (c *Client) resolveInspectedFile(ctx context.Context, want FileRequest, inspection inspectedTorrent) (Resolved, error) {
	if c.store != nil {
		v, err := c.Snapshot(ctx)
		if err != nil {
			return Resolved{}, err
		}
		return v.resolveInspectedFile(ctx, want, inspection)
	}
	if err := c.authorizeFileRequest(ctx, want); err != nil {
		return Resolved{}, err
	}
	return c.resolveAuthorizedFile(ctx, want, inspection)
}

func (c *Client) resolveAuthorizedFile(ctx context.Context, want FileRequest, inspection inspectedTorrent) (Resolved, error) {
	detail := inspection.detail
	if inspection.scope != c.CredentialScope() || detail.ID != want.TorrentID || detail.Hash != want.Hash {
		return Resolved{}, ErrMismatch
	}
	if detail.Status != "downloaded" || detail.Progress != 100 {
		return Resolved{}, ErrPending
	}
	// Links correspond to selected files, not raw numeric file IDs. Validate both
	// the selected-list shape and unrestrict's returned filename/size before use.
	index, chosen, count := -1, false, 0
	for _, f := range detail.Files {
		if f.Path == want.Path && f.Bytes == want.Bytes {
			if !f.Selected {
				return Resolved{}, ErrPending
			}
			index = count
			chosen = true
		}
		if f.Selected {
			count++
		}
	}
	if !chosen {
		return Resolved{}, ErrMismatch
	}
	if len(inspection.links) != count {
		// Selecting a whole season can give RD one compressed pack rather than
		// one link per selected file. Confirm that shape through unrestrict;
		// never guess which episode a mismatched link represents.
		if count > 1 && len(inspection.links) == 1 {
			result, e := c.unrestrictFile(ctx, inspection.links[0])
			if e != nil {
				return Resolved{}, e
			}
			if strings.EqualFold(path.Ext(result.Filename), ".rar") {
				return Resolved{}, ErrArchive
			}
		}
		return Resolved{}, ErrIncomplete
	}
	if index < 0 || index >= len(inspection.links) {
		return Resolved{}, ErrIncomplete
	}
	result, err := c.unrestrictFile(ctx, inspection.links[index])
	if err != nil {
		return Resolved{}, err
	}
	if result.Filename != path.Base(want.Path) || result.Bytes != want.Bytes {
		return Resolved{}, ErrMismatch
	}
	if !ValidDownloadURL(result.URL) {
		return Resolved{}, ErrIncomplete
	}
	return result, nil
}

func (c *Client) unrestrictFile(ctx context.Context, raw string) (Resolved, error) {
	link, err := url.Parse(raw)
	if err != nil || link.Scheme != "https" || link.Host != "real-debrid.com" || link.User != nil || !strings.HasPrefix(link.Path, "/d/") {
		return Resolved{}, ErrIncomplete
	}
	var result struct {
		Download string `json:"download"`
		Filename string `json:"filename"`
		Filesize int64  `json:"filesize"`
	}
	if _, err = c.request(ctx, "POST", "unrestrict/link", url.Values{"link": {link.String()}}, &result); err != nil {
		return Resolved{}, err
	}
	return Resolved{URL: result.Download, Bytes: result.Filesize, Filename: result.Filename}, nil
}

func ValidDownloadURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" && len(raw) < 8192 && strings.HasSuffix(u.Hostname(), ".download.real-debrid.com")
}
