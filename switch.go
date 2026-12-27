package main

import (
	"context"
	"time"
)

type pauseFn func(context.Context, time.Duration) bool

func wait(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// Caller owns the DDC queue. Invalid reads never count as a mismatch.
// A failed write may have reached the panel, so still verify it.
func switchInput(ctx context.Context, h Hardware, display string, target int, recentWrite bool,
	pause pauseFn, report func(string, int)) {
	read := func() int {
		if ctx.Err() != nil {
			return 0
		}
		n, err := h.Read(ctx, display)
		if err != nil || !validCode(n) {
			return 0
		}
		return n
	}
	report("reading", 0)
	// A quick reversal may arrive while the previous input is still syncing.
	// Give reads a bounded recovery window. Never guess an input.
	preflight := func() int {
		for i := 0; i < 3; i++ {
			if i > 0 && !pause(ctx, 1500*time.Millisecond) {
				return 0
			}
			if n := read(); n != 0 {
				return n
			}
			if ctx.Err() != nil {
				return 0
			}
		}
		return 0
	}
	n := preflight()
	if n == target && recentWrite {
		// The previous command could still take effect after this first match.
		report("verifying", n)
		if !pause(ctx, 3*time.Second) || ctx.Err() != nil {
			return
		}
		n = preflight()
		if n != 0 && n != target {
			if !pause(ctx, 1500*time.Millisecond) || ctx.Err() != nil {
				return
			}
			if second := read(); second != n {
				if second == target {
					report("already", target)
				} else {
					report("uncertain", 0)
				}
				return
			}
		}
	}
	if n == 0 {
		report("unreadable", 0)
		return
	}
	if n == target {
		report("already", n)
		return
	}
	for attempt := 1; attempt <= 2; attempt++ {
		if ctx.Err() != nil {
			return
		}
		report("writing", n)
		if ctx.Err() != nil {
			return
		}
		err := h.Write(ctx, display, target)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			report("writeError", 0)
		} else {
			report("sent", 0)
			report("verifying", 0)
		}
		// Require two spaced positive observations of the same input.
		last := 0
		for i := 0; i < 6; i++ {
			delay := 1500 * time.Millisecond
			if last == target {
				delay = 3 * time.Second
			}
			if !pause(ctx, delay) || ctx.Err() != nil {
				return
			}
			n = read()
			if n == 0 {
				last = 0
				continue
			}
			report("verifying", n)
			if n == last {
				if n == target {
					report("confirmed", n)
					return
				}
				break
			}
			last = n
			n = 0
		}
		if n == 0 {
			report("uncertain", 0)
			return
		}
		if attempt == 2 {
			report("mismatch", n)
			return
		}
		report("retry", n)
	}
}
