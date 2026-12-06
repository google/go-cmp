// Copyright 2026, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build race

package cmp_test

import (
	"context"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// Reproduces golang/go#74460 / google/go-cmp#381.
//
// cmp.Diff is given mismatched types (a value and a pointer to a copy of
// it), so the whole thing is formatted as one leaf instead of being walked
// field by field. constantStringer.String always returns the same text, so
// both sides render identically at low verbosity and cmp escalates to a
// level that distrusts Stringer, falling back to reflecting over the
// embedded time.Time's unexported fields directly. If that time.Time's
// Location is still lazily uninitialized, the reflection races with time's
// own sync.Once-guarded init.
const timeRaceHelperEnv = "GO_CMP_TIME_RACE_HELPER"

type constantStringer struct{}

func (constantStringer) String() string { return "<redacted>" }

type withTimestamp struct {
	constantStringer
	At time.Time
}

func TestDiffDoesNotRaceOnLazyLocationInit(t *testing.T) {
	if os.Getenv(timeRaceHelperEnv) == "1" {
		raceLocationInitAgainstDiff()
		return
	}

	// Needs a Location that's genuinely still uninitialized for the whole
	// run, which a shared test binary can't guarantee - run in a fresh one.
	cmd := exec.Command(os.Args[0], "-test.run=^TestDiffDoesNotRaceOnLazyLocationInit$")
	cmd.Env = append(os.Environ(), timeRaceHelperEnv+"=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("subprocess failed: %v\n%s", err, out)
	}
}

func raceLocationInitAgainstDiff() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	at := time.Now()
	// Point time.Local elsewhere so nothing but the goroutines below ever
	// touches at's own, still-uninitialized Location again.
	time.Local = time.FixedZone("elsewhere", 0)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			x := withTimestamp{At: at}
			y := &x
			cmp.Diff(x, y)
		}
	}()
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			// Drives at's lazy Location init through its proper,
			// synchronized path, concurrently with the Diffs above.
			_, _ = at.Zone()
		}
	}()
	wg.Wait()
}

func TestFormatValueTimeLocationStillDisambiguates(t *testing.T) {
	utc := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	fixed := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.FixedZone("UTC", 0))
	if utc == fixed {
		t.Fatal("test requires time values with distinct Location pointers")
	}
	if utc.String() != fixed.String() {
		t.Fatal("test requires time values with identical String output")
	}

	x := withTimestamp{At: utc}
	y := &withTimestamp{At: fixed}
	if diff := cmp.Diff(x, y); diff == "" {
		t.Fatalf("cmp.Diff(%#v, %#v) reported no difference", x, y)
	}
}
