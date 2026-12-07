// Copyright © 2025-2026 Prabhjot Singh Sethi, All Rights reserved
// Author: Prabhjot Singh Sethi <prabhjot.sethi@gmail.com>

package table

import (
	"context"
	"log"
	"time"

	"github.com/go-core-stack/core/db"
)

// recordEventGap is the resync hook for an event logger. When its change
// stream lost continuity, the changes between the loss and the reopen are
// never delivered, so they cannot be logged; the hook writes a gap marker
// in the same log with the time the stream was reopened, so a reader of
// the event log knows events for that collection may be missing before
// that point. Registering it keeps the watch out of the failed state: the
// logger itself recovers.
//
// Core's WithResync asks a hook to reload, not only to log. This hook is a
// deliberate exception: an event logger has nothing to reload, since the
// changes in the gap are gone from the stream, so writing the marker is the
// whole of its recovery and it returns nil.
func recordEventGap(collection string) db.WatchOption {
	return db.WithResync(func(ctx context.Context) error {
		log.Print(eventGapMessage(collection, time.Now()))
		return nil
	})
}

// eventGapMessage is the gap marker for collection, reopened at reopened.
func eventGapMessage(collection string, reopened time.Time) string {
	return "event log gap: change stream for " + collection +
		" lost continuity and was reopened at " +
		reopened.UTC().Format(time.RFC3339Nano) +
		"; changes made before then since the last logged event were not logged"
}
