package garminsync

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/store"
)

// Syncer runs syncs one at a time and records how each went in the store's sync state.
type Syncer struct {
	from  *garmin.Client
	to    *store.Store
	clock diary.Clock

	mu      sync.Mutex    // held while a sync runs
	started atomic.Uint64 // how many syncs have started
}

// NewSyncer returns a Syncer that copies from Garmin into the store.
func NewSyncer(from *garmin.Client, to *store.Store, clock diary.Clock) *Syncer {
	return &Syncer{from: from, to: to, clock: clock}
}

// Sync runs a sync and records its outcome. A call made while another sync runs waits for it,
// and then runs only if no sync has started since the call was made: the one that did already
// fetched what this call asked for.
func (s *Syncer) Sync(ctx context.Context) error {
	asked := s.started.Load()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started.Load() != asked {
		return nil
	}
	s.started.Add(1)
	at := s.clock.Now()
	_, err := Run(ctx, s.from, s.to, diary.DateOf(at.In(s.clock.Home)))
	if err != nil {
		if rerr := s.to.RecordSyncFailure(ctx, at, err.Error()); rerr != nil {
			return errors.Join(err, fmt.Errorf("record the failed sync: %w", rerr))
		}
		return err
	}
	if err := s.to.RecordSyncSuccess(ctx, at); err != nil {
		return fmt.Errorf("record the sync: %w", err)
	}
	return nil
}
