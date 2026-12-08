package addons

import (
	"context"
	"errors"
	"time"

	"entertainmentdistrict/internal/accounts"
	"entertainmentdistrict/internal/database"
	"entertainmentdistrict/internal/realdebrid"
)

// Each strategy shares the existing preparation deadline. Reserve time for the
// remaining strategies, rather than letting an RD timeout starve the add-on URL.
func selectionContext(ctx context.Context, remaining int) (context.Context, context.CancelFunc) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return context.WithTimeout(ctx, mediaPreparationTimeout/time.Duration(remaining))
	}
	return context.WithTimeout(ctx, time.Until(deadline)/time.Duration(remaining))
}

func (s *Service) authorizeSelection(ctx context.Context, auth *accounts.NativeAuth, g accounts.NativeGrant, v selected, id string) error {
	if _, err := s.selectedForPlayback(ctx, g, v.media, id); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer database.Rollback(tx)
	if err = auth.AuthorizeMutation(ctx, tx, g); err != nil {
		return err
	}
	if err = fence(ctx, tx, v.link, g.User.ID); err != nil {
		return err
	}
	return policyFence(ctx, tx, v.descriptor.PolicyKey())
}

func (s *Service) prepareSelected(ctx context.Context, auth *accounts.NativeAuth, g accounts.NativeGrant, v selected, id string) (prepared, time.Duration, error) {
	if v.source.InfoHash == "" {
		p, err := s.preparePlayback(ctx, v.source)
		return p, 0, err
	}
	strategies := []string{"rd_file"}
	if v.media.Kind == "episode" {
		strategies = append([]string{"rd_videos"}, strategies...)
	}
	if v.source.FallbackURL != "" {
		strategies = append(strategies, "addon_url")
	}
	var resolution time.Duration
	var last error
	for i, strategy := range strategies {
		if err := ctx.Err(); err != nil {
			return prepared{}, resolution, err
		}
		if err := s.authorizeSelection(ctx, auth, g, v, id); err != nil {
			return prepared{}, resolution, err
		}
		stage, cancel := selectionContext(ctx, len(strategies)-i)
		source := v.source
		var err error
		if strategy == "addon_url" {
			source.URL, source.Headers = source.FallbackURL, source.FallbackHeaders
			source.RDFile, source.RDScope = nil, ""
		} else {
			started := time.Now()
			source, err = s.resolveRDSelection(stage, source, strategy == "rd_videos")
			resolution += time.Since(started)
		}
		var p prepared
		if err == nil {
			p, err = s.preparePlayback(stage, source)
		}
		cancel()
		if err == nil {
			return p, resolution, nil
		}
		p.startup.close()
		last = err
		if s.logger != nil {
			s.logger.WarnContext(ctx, "selected source strategy failed", "operation", "addon_prepare", "strategy", strategy, "media", v.media.ID, "reason", selectionFailure(err))
		}
	}
	if err := ctx.Err(); err != nil {
		return prepared{}, resolution, err
	}
	return prepared{}, resolution, last
}

func selectionFailure(err error) string {
	for _, failure := range []struct {
		err  error
		code string
	}{
		{context.DeadlineExceeded, "timeout"}, {context.Canceled, "cancelled"},
		{realdebrid.ErrPending, "rd_pending"}, {realdebrid.ErrArchive, "rd_archive"},
		{realdebrid.ErrRejected, "rd_rejected"}, {realdebrid.ErrCredentials, "rd_credentials"},
		{realdebrid.ErrNotConfigured, "rd_not_configured"}, {realdebrid.ErrLimited, "rd_limited"},
		{realdebrid.ErrInfringing, "rd_infringing"}, {realdebrid.ErrMismatch, "rd_mismatch"},
		{ErrSelection, "source_changed"}, {ErrUnsupported, "unsupported_media"},
	} {
		if errors.Is(err, failure.err) {
			return failure.code
		}
	}
	return "unavailable"
}
