// Copyright © 2025-2026 Prabhjot Singh Sethi, All Rights reserved
// Author: Prabhjot Singh Sethi <prabhjot.sethi@gmail.com>

package table

import (
	"testing"
	"time"
)

func TestEventGapMessage(t *testing.T) {
	reopened := time.Date(2026, 12, 7, 11, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))
	want := "event log gap: change stream for " + OrgUnitUserCollectionName +
		" lost continuity and was reopened at 2026-12-07T05:30:00Z" +
		"; changes made before then since the last logged event were not logged"
	if got := eventGapMessage(OrgUnitUserCollectionName, reopened); got != want {
		t.Errorf("eventGapMessage = %q, want %q", got, want)
	}
}
